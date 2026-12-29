package organizer

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	queryRecycleBin       = windows.NewLazySystemDLL("shell32.dll").NewProc("SHQueryRecycleBinW")
	createCOM             = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	shellItem             = windows.NewLazySystemDLL("shell32.dll").NewProc("SHCreateItemFromParsingName")
	fileOperationClass, _ = windows.GUIDFromString("{3AD05575-8857-4850-9277-11B85BDB8E09}")
	fileOperationIID, _   = windows.GUIDFromString("{947AAB5F-0A5C-4C13-B4D6-4BF7836FC9F8}")
	shellItemIID, _       = windows.GUIDFromString("{43826D1E-E718-42EE-BC55-A1E261C37BFE}")
	sinkIID, _            = windows.GUIDFromString("{04B0F1A7-9490-44BC-96E1-4296A31252E2}")
	unknownIID, _         = windows.GUIDFromString("{00000000-0000-0000-C000-000000000046}")
)

// A process-lifetime IFileOperationProgressSink. Veto permanent deletions,
// including a Shell retry without TSF_DELETE_RECYCLE_IF_POSSIBLE.
var recycleSink = &struct{ table *[19]uintptr }{}

func init() {
	recycle = recycleWindows
	ok := syscall.NewCallback(func(uintptr) uintptr { return 0 })
	ref := syscall.NewCallback(func(uintptr) uintptr { return 1 })
	query := syscall.NewCallback(func(this uintptr, iid *windows.GUID, out *uintptr) uintptr {
		if *iid != sinkIID && *iid != unknownIID {
			*out = 0
			return 0x80004002 // E_NOINTERFACE
		}
		*out = this
		return 0
	})
	preDelete := syscall.NewCallback(func(_ uintptr, flags uint32, _ uintptr) uintptr {
		const recycleIfPossible = 0x80
		if flags&recycleIfPossible == 0 {
			return 0x80004004 // E_ABORT
		}
		return 0
	})
	// On Windows x64 unused trailing arguments can be ignored.
	recycleSink.table = &[19]uintptr{query, ref, ref, ok, ok, ok, ok, ok, ok, ok, ok, preDelete, ok, ok, ok, ok, ok, ok, ok}
}

type shellObject struct{ vtable *[23]uintptr }

func (o *shellObject) release() {
	syscall.SyscallN(o.vtable[2], uintptr(unsafe.Pointer(o)))
}

func recycleWindows(path string) error {
	if !shellRecycle(path) {
		return fmt.Errorf("Nem sikerült a Lomtárba helyezni: %s", path)
	}
	return nil
}

func shellRecycle(path string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil && err != syscall.Errno(1) {
		return false
	}
	defer windows.CoUninitialize()
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	// Reject volumes without a Shell Recycle Bin before queuing any deletion.
	var root [windows.MAX_PATH]uint16
	if windows.GetVolumePathName(ptr, &root[0], uint32(len(root))) != nil {
		return false
	}
	// SHQUERYRBINFO is packed: DWORD cbSize followed by two 64-bit counts.
	var info [5]uint32
	info[0] = uint32(unsafe.Sizeof(info))
	status, _, _ := queryRecycleBin.Call(uintptr(unsafe.Pointer(&root[0])), uintptr(unsafe.Pointer(&info)))
	if status != 0 {
		return false
	}
	var op, item *shellObject
	hr, _, _ := createCOM.Call(uintptr(unsafe.Pointer(&fileOperationClass)), 0, 1, uintptr(unsafe.Pointer(&fileOperationIID)), uintptr(unsafe.Pointer(&op)))
	if int32(hr) < 0 {
		return false
	}
	defer op.release()
	hr, _, _ = shellItem.Call(uintptr(unsafe.Pointer(ptr)), 0, uintptr(unsafe.Pointer(&shellItemIID)), uintptr(unsafe.Pointer(&item)))
	if int32(hr) < 0 {
		return false
	}
	defer item.release()

	const (
		setOperationFlags       = 5
		deleteItem              = 18
		performOperations       = 21
		getAnyOperationsAborted = 22
		silent                  = 0x4
		noConfirmation          = 0x10
		noErrorUI               = 0x400
		recycleOnDelete         = 0x80000
		earlyFailure            = 0x100000
	)
	self := uintptr(unsafe.Pointer(op))
	hr, _, _ = syscall.SyscallN(op.vtable[setOperationFlags], self, silent|noConfirmation|noErrorUI|recycleOnDelete|earlyFailure)
	if int32(hr) < 0 {
		return false
	}
	hr, _, _ = syscall.SyscallN(op.vtable[deleteItem], self, uintptr(unsafe.Pointer(item)), uintptr(unsafe.Pointer(recycleSink)))
	if int32(hr) < 0 {
		return false
	}
	hr, _, _ = syscall.SyscallN(op.vtable[performOperations], self)
	if int32(hr) < 0 {
		return false
	}
	var aborted int32
	hr, _, _ = syscall.SyscallN(op.vtable[getAnyOperationsAborted], self, uintptr(unsafe.Pointer(&aborted)))
	if int32(hr) < 0 || aborted != 0 {
		return false
	}
	_, err = os.Lstat(path)
	return os.IsNotExist(err)
}
