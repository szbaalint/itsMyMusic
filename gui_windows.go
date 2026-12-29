package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	winapi "golang.org/x/sys/windows"

	"github.com/pkg/browser"
	"itsMyMusic/internal/applog"
	"itsMyMusic/internal/language"
	"itsMyMusic/internal/organizer"
	"itsMyMusic/internal/spotify"
	"itsMyMusic/internal/update"
)

//go:embed all:frontend/dist
var assets embed.FS

type Desktop struct {
	updateMu        sync.Mutex
	sdk             spotifyFrame
	spotify         *spotify.Client
	playback        *organizer.Playback
	analysis        *organizer.Playback
	playbackVersion uint64
	ctx             context.Context
	mu              sync.RWMutex
	current         *organizer.Catalog
	plan            *organizer.Plan
	sequence        int
	review          *organizer.TagBatch
	backupMu        sync.Mutex
	cancelBackup    context.CancelFunc
	downloadMu      sync.Mutex
	downloads       context.Context
	cancelDownloads context.CancelFunc
}

// Downloads running together share a context. The next one after a stop starts anew.
func (d *Desktop) downloadContext() context.Context {
	d.downloadMu.Lock()
	defer d.downloadMu.Unlock()
	if d.downloads == nil || d.downloads.Err() != nil {
		d.downloads, d.cancelDownloads = context.WithCancel(context.Background())
	}
	return d.downloads
}

func (d *Desktop) CancelDownloads() {
	d.downloadMu.Lock()
	defer d.downloadMu.Unlock()
	if d.cancelDownloads != nil {
		d.cancelDownloads()
	}
}

func (d *Desktop) SpotifyStatus() (spotify.Status, error) { return d.spotify.Status() }
func (d *Desktop) SpotifyLogin() (opErr error) {
	defer applog.Operation("Spotify bejelentkezés")(&opErr)
	defer runtime.WindowShow(d.ctx)
	defer runtime.WindowUnminimise(d.ctx)
	return d.spotify.Login(d.ctx, browser.OpenURL)
}
func (d *Desktop) CancelSpotifyLogin()  { d.spotify.Cancel() }
func (d *Desktop) SpotifyLogout() error { return d.spotify.Logout() }
func (d *Desktop) SpotifyTracks(link string) (tracks []spotify.Track, opErr error) {
	defer applog.Operation("Spotify lista beolvasása")(&opErr)
	return d.spotify.Tracks(d.ctx, organizer.SpotifyPlaylistID(link))
}

func (d *Desktop) Playlists() (lists []organizer.Playlist, opErr error) {
	defer applog.Operation("Lejátszási listák beolvasása")(&opErr)
	d.mu.RLock()
	defer d.mu.RUnlock()
	return organizer.Playlists()
}

func (d *Desktop) ChangePlaylist(action, id, value string, trackID int) (lists []organizer.Playlist, opErr error) {
	defer applog.Operation("Lejátszási lista módosítása")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current.ChangePlaylist(action, id, value, trackID)
}

func (d *Desktop) ExportPlaylist(id, format string, copyFiles bool, tracks []organizer.ExportTrack) (path string, opErr error) {
	defer applog.Operation("Lejátszási lista exportálása")(&opErr)
	dir, err := runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: language.Text("Choose export folder", "Exportmappa kiválasztása"), CanCreateDirectories: true})
	if err != nil || dir == "" {
		return "", err
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.current.ExportPlaylist(dir, id, format, copyFiles, tracks, func(path string) (bool, error) {
		answer, err := runtime.MessageDialog(d.ctx, runtime.MessageDialogOptions{
			Type: runtime.QuestionDialog, Title: language.Text("Overwrite playlist?", "Felülírod a lejátszási listát?"),
			Message:       path + language.Text("\n\nThis playlist already exists. Move it to the Recycle Bin and replace it?", "\n\nEz a lejátszási lista már létezik. Lomtárba helyezed és felülírod az új listával?"),
			DefaultButton: "No", CancelButton: "No",
		})
		return answer == "Yes", err
	})
}

func (d *Desktop) Previous() string {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return organizer.LastFolder()
}

func (d *Desktop) Preferences() (organizer.Preferences, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return organizer.LoadPreferences()
}

func (d *Desktop) SavePreferences(p organizer.Preferences) (opErr error) {
	defer applog.Operation("Beállítások mentése")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := organizer.SavePreferences(p); err != nil {
		return err
	}
	language.Set(p.Language)
	return nil
}

func (d *Desktop) CheckForUpdates() (version string, err error) {
	defer applog.Operation("Frissítések ellenőrzése")(&err)
	p, err := d.Preferences()
	if err != nil || !p.CheckUpdates {
		return "", err
	}
	return update.Check(d.ctx, p.UpdateURL, appVersion)
}

func (d *Desktop) InstallUpdate() (err error) {
	if !d.updateMu.TryLock() {
		return fmt.Errorf("Már folyamatban van egy frissítés.")
	}
	defer d.updateMu.Unlock()
	defer applog.Operation("Frissítés telepítése")(&err)
	p, err := d.Preferences()
	if err != nil {
		return err
	}
	if !p.CheckUpdates || !update.ValidURL(p.UpdateURL) {
		return fmt.Errorf("Ellenőrizd a frissítési beállításokat.")
	}
	err = update.Install(d.ctx, p.UpdateURL, appVersion, func(path string) error {
		return winapi.ShellExecute(0, winapi.StringToUTF16Ptr("runas"), winapi.StringToUTF16Ptr(path), nil, nil, winapi.SW_SHOWNORMAL)
	})
	if err == nil {
		runtime.Quit(d.ctx)
	}
	return err
}

func (d *Desktop) ChooseHome() (string, error) {
	return runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: language.Text("Choose settings folder", "Beállítások mappájának kiválasztása")})
}

func downloadLimit() int {
	p, err := organizer.LoadPreferences()
	if err != nil {
		applog.Error.Print(err)
		return 1
	}
	return p.Workers()
}

func (d *Desktop) DownloadLimit() int {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return downloadLimit()
}

func (d *Desktop) Open(mode string) (out *organizer.Library, opErr error) {
	defer applog.Operation("Gyűjtemény megnyitása")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	var path string
	switch mode {
	case "previous":
		path = organizer.LastFolder()
	case "refresh":
		if d.current != nil {
			path = d.current.Library.Root
		}
	case "choose":
		var err error
		path, err = runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: language.Text("Choose music folder", "Zenemappa kiválasztása")})
		if err != nil || path == "" {
			return nil, err
		}
	}
	if path == "" {
		return nil, fmt.Errorf("Nincs kiválasztott mappa")
	}
	recovered, recoverErr := organizer.RecoverMoves()
	if recoverErr != nil {
		applog.Error.Print(recoverErr)
	}
	c, err := organizer.ScanCatalog(path)
	if err != nil {
		return nil, err
	}
	if err = organizer.SaveFolder(path); err != nil {
		c.Library.Warning = err.Error()
		applog.Error.Print(err)
	}
	d.plan = nil
	d.review = nil
	if err = c.LoadFlags(); err != nil {
		c.Library.Warning = strings.TrimSpace(c.Library.Warning + " A mappajelölések nem olvashatók: " + err.Error())
		applog.Error.Print(err)
	}
	var notes []string
	if c.Library.Warning != "" {
		notes = append(notes, c.Library.Warning)
	}
	if recovered > 0 {
		notes = append(notes, fmt.Sprintf("Félbeszakadt áthelyezés helyreállítva, fájlok: %d", recovered))
	}
	if recoverErr != nil {
		notes = append(notes, "A félbeszakadt áthelyezés helyreállítása sikertelen: "+recoverErr.Error())
	}
	c.Library.Warning = strings.Join(notes, " · ")
	d.analysis.Close()
	d.analysis = nil
	d.current = c
	applog.Info.Printf("Gyűjtemény: %q, %d elem", path, len(c.Library.Entries))
	return &c.Library, nil
}

func (d *Desktop) LastBackup() (organizer.BackupStatus, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.current == nil {
		return organizer.BackupStatus{}, fmt.Errorf("Nincs kiválasztott mappa")
	}
	return d.current.LastBackup()
}

func (d *Desktop) BackupSize() (organizer.BackupSize, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	if d.current == nil {
		return organizer.BackupSize{}, fmt.Errorf("Nincs kiválasztott mappa")
	}
	return d.current.BackupSize(d.ctx)
}

func (d *Desktop) CancelBackup() {
	d.backupMu.Lock()
	defer d.backupMu.Unlock()
	if d.cancelBackup != nil {
		d.cancelBackup()
	}
}

func (d *Desktop) CreateBackup(root string) (out organizer.BackupStatus, opErr error) {
	defer applog.Operation("Biztonsági mentés")(&opErr)
	dir, err := runtime.OpenDirectoryDialog(d.ctx, runtime.OpenDialogOptions{Title: language.Text("Choose backup folder", "Mentési mappa kiválasztása"), CanCreateDirectories: true})
	if err != nil || dir == "" {
		return out, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.current == nil || d.current.Library.Root != root {
		return out, fmt.Errorf("Nincs kiválasztott mappa")
	}
	ctx, cancel := context.WithCancel(d.ctx)
	d.backupMu.Lock()
	d.cancelBackup = cancel
	d.backupMu.Unlock()
	defer func() {
		cancel()
		d.backupMu.Lock()
		d.cancelBackup = nil
		d.backupMu.Unlock()
	}()
	return d.current.Backup(ctx, dir, downloadLimit(), func(done, total int) {
		runtime.EventsEmit(d.ctx, "backup:progress", done, total)
	})
}

func (d *Desktop) CloudFiles(ids []int) (out []int, opErr error) {
	defer applog.Operation("Elérhetőség")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current.CloudFiles(ids)
}

func (d *Desktop) DownloadFiles(ids []int) []organizer.DownloadResult {
	// Transfers may take minutes. Do not block playback or closing the app.
	ctx := d.downloadContext()
	d.mu.RLock()
	current, limit := d.current, downloadLimit()
	d.mu.RUnlock()
	applog.Info.Printf("Letöltés: %d fájl", len(ids))
	results := current.DownloadFiles(ctx, ids, limit, func(done int) {
		runtime.EventsEmit(d.ctx, "optimization:download", done)
	})
	for _, r := range results {
		if r.Error != "" && !r.Cancelled {
			applog.Error.Printf("Letöltés #%d: %s", r.ID, r.Error)
		}
	}
	applog.Info.Printf("Letöltés kész: %d fájl", len(results))
	return results
}

func (d *Desktop) ChooseAlbum(id, index, album int) (out *organizer.Plan, opErr error) {
	defer applog.Operation("Albumválasztás")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.plan == nil || d.plan.ID != id {
		return nil, fmt.Errorf("Az előnézet lejárt")
	}
	if err := d.plan.ChooseAlbum(index, album); err != nil {
		return nil, err
	}
	d.sequence++
	d.plan.ID = d.sequence
	return d.plan, nil
}

func (d *Desktop) ResolveConflicts(id int, decisions []organizer.ConflictDecision) (out *organizer.Plan, opErr error) {
	defer applog.Operation("Ütközések feloldása")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.plan == nil || d.plan.ID != id {
		return nil, fmt.Errorf("Az előnézet lejárt")
	}
	if err := d.plan.ResolveConflicts(decisions); err != nil {
		return nil, err
	}
	d.sequence++
	d.plan.ID = d.sequence
	return d.plan, nil
}

func (d *Desktop) ReviewTags(ids []int) (out *organizer.TagBatch, opErr error) {
	defer applog.Operation("Címkeelemzés")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.plan = nil
	d.review = nil
	rows, err := d.current.ReviewTags(ids)
	if err != nil {
		return nil, err
	}
	d.sequence++
	d.review = &organizer.TagBatch{ID: d.sequence, Rows: rows}
	return d.review, nil
}

func (d *Desktop) ResetTagColumn(id int, field string) (*organizer.TagBatch, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.review == nil || d.review.ID != id {
		return nil, fmt.Errorf("Az előnézet lejárt. Indíts új elemzést.")
	}
	d.review.ResetColumn(field)
	return d.review, nil
}

func (d *Desktop) EditTag(batchID, fileID int, field, value string) (out organizer.TagReview, opErr error) {
	defer applog.Operation("Címke szerkesztése")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.review == nil || d.review.ID != batchID {
		return out, fmt.Errorf("Az előnézet lejárt. Indíts új elemzést.")
	}
	return d.review.Edit(fileID, field, value)
}

func (d *Desktop) SaveTags(id int) (out organizer.SaveResult, opErr error) {
	defer applog.Operation("Címkementés")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.review == nil || id != d.review.ID {
		return organizer.SaveResult{}, fmt.Errorf("Az előnézet lejárt. Indíts új elemzést.")
	}
	review := d.review
	d.review = nil
	return d.current.SaveTagsWithProgress(review.Rows, func(done, total int) {
		runtime.EventsEmit(d.ctx, "optimization:save", done, total)
	}), nil
}

func (d *Desktop) DiscardReview(id int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.review != nil && d.review.ID == id {
		d.review = nil
	}
}

func (d *Desktop) PreviewFolders(ids []int, collection bool, folder string, groupByArtist, groupByAlbum bool) (out *organizer.Plan, opErr error) {
	defer applog.Operation("Mappaterv")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.plan = nil
	d.review = nil
	plan, err := d.current.PlanLayout(ids, collection, folder, groupByArtist, groupByAlbum)
	if err != nil {
		return nil, err
	}
	d.sequence++
	plan.ID = d.sequence
	d.plan = plan
	return plan, nil
}

func (d *Desktop) RefreshFolders(id int, collection bool, folder string, groupByArtist, groupByAlbum bool) (*organizer.Plan, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.plan == nil || d.plan.ID != id {
		return nil, fmt.Errorf("Az előnézet lejárt")
	}
	if err := d.plan.Retarget(collection, folder, groupByArtist, groupByAlbum); err != nil {
		return nil, err
	}
	d.sequence++
	d.plan.ID = d.sequence
	return d.plan, nil
}

func (d *Desktop) RejectFolders(id int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.plan != nil && d.plan.ID == id {
		d.plan = nil
		d.review = nil
	}
}

func (d *Desktop) ApplyFolders(id int) (out organizer.MoveResult, opErr error) {
	defer applog.Operation("Áthelyezés")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.plan == nil || d.plan.ID != id || d.plan.Count == 0 {
		return organizer.MoveResult{}, fmt.Errorf("Az előnézet lejárt. Indíts új elemzést.")
	}
	plan := d.plan
	d.plan = nil
	d.review = nil
	out = plan.ApplyAndMark()
	if out.Error != "" || out.Warning != "" {
		applog.Error.Printf("Áthelyezés: %s %s", out.Error, out.Warning)
	}
	applog.Info.Printf("Áthelyezve: %d fájl", out.Moved)
	return out, nil
}

func (d *Desktop) OpenContainingFolder(id int) (opErr error) {
	defer applog.Operation("Tartalmazó mappa")(&opErr)
	d.mu.Lock()
	current := d.current
	d.mu.Unlock()
	if current == nil || id < 0 || id >= len(current.Library.Entries) {
		return fmt.Errorf("Érvénytelen fájlazonosító")
	}
	entry := current.Library.Entries[id]
	if entry.Dir || entry.Folder == "" {
		return fmt.Errorf("Nincs kiválasztott fájl")
	}
	return explore(entry.Folder)
}

func (d *Desktop) ExploreFolder(id int) (opErr error) {
	defer applog.Operation("Intéző")(&opErr)
	d.mu.Lock()
	path, err := d.current.FolderPath(id)
	d.mu.Unlock()
	if err != nil {
		return err
	}
	return explore(path)
}

func (d *Desktop) SetOptimized(id int, enabled bool) (opErr error) {
	defer applog.Operation("Optimalizáltság módosítása")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.current.SetOptimized(id, enabled)
}

func (d *Desktop) Rename(id int, name string) (warning string, err error) {
	defer applog.Operation("Átnevezés")(&err)
	d.mu.Lock()
	defer d.mu.Unlock()
	warning, err = d.current.Rename(id, name)
	if err == nil {
		d.plan = nil
		d.review = nil
	}
	return warning, err
}

func (d *Desktop) DeleteFolders(ids []int) (out int, opErr error) {
	defer applog.Operation("Törlés")(&opErr)
	d.mu.Lock()
	defer d.mu.Unlock()
	deleted, err := d.current.DeleteFolders(ids, func(paths []string, nonempty int) (bool, error) {
		list := strings.Join(paths[:min(len(paths), 10)], "\n")
		if len(paths) > 10 {
			list += fmt.Sprintf(language.Text("\n… and %d more folders", "\n… és még %d mappa"), len(paths)-10)
		}
		answer, err := runtime.MessageDialog(d.ctx, runtime.MessageDialogOptions{
			Type: runtime.QuestionDialog, Title: language.Text("Delete folders", "Mappák törlése"),
			Message:       fmt.Sprintf(language.Text("Selected folders: %d. Non-empty folders: %d.\n\n%s\n\nMove all selected folders, including their files and subfolders, to the Recycle Bin?", "Kijelölt mappák: %d. Ebből %d nem üres.\n\n%s\n\nLomtárba helyezed a teljes kijelölést az összes fájllal és almappával együtt?"), len(paths), nonempty, list),
			DefaultButton: "No", CancelButton: "No",
		})
		return answer == "Yes", err
	})
	if deleted > 0 || err != nil {
		d.plan = nil
		d.review = nil
	}
	if err != nil {
		return 0, fmt.Errorf("Törölt mappák: %d. %w", deleted, err)
	}
	return deleted, nil
}

func explore(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("A mappa már nem létezik")
	}
	folder, err := winapi.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	return winapi.ShellExecute(0, winapi.StringToUTF16Ptr("explore"), folder, nil, nil, winapi.SW_SHOWNORMAL)
}

func (d *Desktop) BeginAnalysis(id int, expected string) (organizer.AnalysisSource, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.analysis.Close()
	p, source, err := d.current.PrepareAnalysis(id, expected)
	d.analysis = p
	return source, err
}

func (d *Desktop) EndAnalysis(url string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.analysis != nil && d.analysis.Info.URL == url {
		d.analysis.Close()
		d.analysis = nil
	}
}

func (d *Desktop) SaveAnalysis(url, bpm, key string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.analysis == nil || d.analysis.Info.URL != url {
		return fmt.Errorf("Az előnézet lejárt")
	}
	p := d.analysis
	d.analysis = nil
	p.Close()
	return d.current.SaveAnalysis(p, bpm, key)
}

func (d *Desktop) PlayTrack(id int, expected string) (out organizer.PlaybackInfo, opErr error) {
	defer applog.Operation("Lejátszás")(&opErr)
	d.mu.Lock()
	d.stopPlayback()
	version, current := d.playbackVersion, d.current
	d.mu.Unlock()
	track, err := current.PreparePlayback(id, expected)
	if err != nil {
		return out, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.playbackVersion != version {
		track.Close()
		return out, nil
	}
	if err = track.Start(); err != nil {
		track.Close()
		return out, err
	}
	d.playback = track
	return track.Info, nil
}

func (d *Desktop) stopPlayback() {
	d.playbackVersion++
	d.playback.Close()
	d.playback = nil
}

func (d *Desktop) StopPlayback() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.stopPlayback()
}

func (d *Desktop) Inspect(id int) (out organizer.FileInfo, opErr error) {
	defer applog.Operation("Fájladatlap")(&opErr)
	d.mu.Lock()
	current := d.current
	d.mu.Unlock()
	return current.Inspect(id)
}

func (d *Desktop) ReadTags(id int) (out organizer.Details, opErr error) {
	defer applog.Operation("Címkeolvasás")(&opErr)
	ctx := d.downloadContext()
	d.mu.RLock()
	current := d.current
	d.mu.RUnlock()
	return current.Details(ctx, id, false)
}

func (d *Desktop) LocalDetails(root string, ids []int) []organizer.Details {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := []organizer.Details{}
	if d.current == nil || root != d.current.Library.Root {
		return out
	}
	for _, id := range ids {
		item, err := d.current.Details(d.ctx, id, true)
		if err == nil {
			out = append(out, item)
		} else {
			applog.Error.Printf("Háttérolvasás #%d: %v", id, err)
		}
	}
	return out
}

func main() {
	defer applog.Start()()
	web, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		applog.Error.Print(err)
		panic(err)
	}
	prefs, _ := organizer.LoadPreferences()
	language.Set(prefs.Language)
	d := &Desktop{spotify: spotify.New(spotify.WindowsStore{})}
	err = wails.Run(&options.App{
		Title: "itsMyMusic " + appVersion, Width: 1340, Height: 840, MinWidth: 900, MinHeight: 540,
		BackgroundColour: options.NewRGB(16, 19, 25),
		AssetServer:      &assetserver.Options{Assets: web},
		Windows:          &windows.Options{Theme: windows.Dark},
		OnShutdown: func(context.Context) {
			d.spotify.Cancel()
			d.sdk.close()
			d.CancelBackup()
			d.CancelDownloads()
			d.StopPlayback()
		},
		OnStartup: func(ctx context.Context) { d.ctx = ctx },
		Bind:      []interface{}{d},
	})
	if err != nil {
		applog.Error.Print(err)
		panic(err)
	}
}
