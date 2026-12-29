import { tr, message } from "../i18n.js";
import { SpotifyIcon } from "./SpotifyLink.jsx";
import { camelot, keyMatch, bpmMatch } from "../lib/camelot.js";
import { FolderFlag } from "./FolderFlag.jsx";
import React, { useState, useEffect, useMemo, useRef } from "react";
import {
  Cloud,
  GripVertical,
  CircleCheck,
  CircleDashed,
  CircleHelp,
  Folder,
  Search,
  ChevronDown,
  ChevronUp,
  FileMusic,
  File,
  TriangleAlert,
} from "lucide-react";
import { cx, size } from "../lib/format.js";
import { useTrackDrag } from "./useTrackDrag.js";
import { playlistColumns, spotifyWebURL } from "../lib/playlists.js";
import { cleanName, columns } from "../lib/catalog.js";

const mixLabels = {
  exact: "Azonos hangnem",
  compatible: "Kompatibilis hangnem",
  close: "BPM-eltérés legfeljebb 2%",
  near: "BPM-eltérés 2% felett, legfeljebb 5%",
  far: "BPM-eltérés 5% felett",
};
export function Grid({
  widths,
  setWidths,
  rows,
  fields,
  selected,
  selectedIds,
  filteredOut,
  filterText,
  statusFilter,
  select,
  activate,
  entryMenu,
  editing,
  rename,
  cancelRename,
  moveTrack,
  toggleOptimized,
  sort,
  setSort,
  view,
}) {
  const ref = useRef(null);
  const [scroll, setScroll] = useState(0),
    [height, setHeight] = useState(600);

  const rowHeight = 38;
  const [drag, startDrag] = useTrackDrag(ref, rows, rowHeight, moveTrack);
  useEffect(() => {
    const el = ref.current;
    const ob = new ResizeObserver(() => setHeight(el.clientHeight));
    ob.observe(el);
    return () => ob.disconnect();
  }, []);
  useEffect(() => {
    const el = ref.current;
    if (selected < 0) {
      el.scrollTop = 0;
      return;
    }
    const y = selected * rowHeight;
    if (y < el.scrollTop) el.scrollTop = y;
    else if (y + rowHeight > el.scrollTop + height - 36)
      el.scrollTop = y + rowHeight - height + 36;
  }, [selected, height, view, filterText, statusFilter]);
  const start = Math.max(0, Math.floor(scroll / rowHeight) - 6);
  const visible = rows.slice(start, start + Math.ceil(height / rowHeight) + 14);
  const folderWidth = useMemo(
    () =>
      view === "results" || String(view).startsWith("playlist-")
        ? Math.max(
            300,
            Math.min(
              720,
              rows.reduce((n, e) => Math.max(n, e.Folder.length), 0) * 8 + 28,
            ),
          )
        : 0,
    [rows, view],
  );
  const widthFor = (k) =>
    widths[k] ||
    (moveTrack && k === "Ext"
      ? 170
      : k === "Folder"
        ? folderWidth
        : columns[k][1]);
  const template = fields
    .map((k) =>
      k === "Name" && !widths.Name ? "minmax(245px,1fr)" : widthFor(k) + "px",
    )
    .join(" ");
  function resize(ev, k) {
    ev.stopPropagation();
    const x = ev.clientX,
      initial = ev.target.parentElement.offsetWidth;
    const move = (e) =>
      setWidths((w) => ({
        ...w,
        [k]: Math.max(k === "Type" ? 36 : 74, initial + e.clientX - x),
      }));
    window.addEventListener("pointermove", move);
    window.addEventListener(
      "pointerup",
      () => window.removeEventListener("pointermove", move),
      { once: true },
    );
  }
  const reference =
    moveTrack && selectedIds.has(rows[selected]?.ID) ? rows[selected] : null;
  function cell(e, k) {
    if (k === "Name" && rename && editing === e)
      return (
        <input
          className="rename-input"
          aria-label={tr("Új név")}
          autoFocus
          maxLength={255}
          defaultValue={e.Name}
          onFocus={({ target }) => {
            const dot = e.Dir ? -1 : e.Name.lastIndexOf(".");
            target.setSelectionRange(0, dot > 0 ? dot : e.Name.length);
          }}
          onBeforeInput={(event) => {
            if (event.data && !cleanName(event.data)) event.preventDefault();
          }}
          onInput={({ target }) => {
            const clean = cleanName(target.value);
            if (clean === target.value) return;
            const pos = cleanName(
              target.value.slice(0, target.selectionStart),
            ).length;
            target.value = clean;
            target.setSelectionRange(pos, pos);
          }}
          onKeyDown={(event) => {
            event.stopPropagation();
            if (event.nativeEvent.isComposing) return;
            if (event.key === "Escape") cancelRename();
            if (event.key === "Enter" && !event.repeat) {
              event.preventDefault();
              rename(e, event.currentTarget.value);
            }
          }}
          onBlur={cancelRename}
          onClick={(event) => event.stopPropagation()}
          onDoubleClick={(event) => event.stopPropagation()}
          onContextMenu={(event) => event.stopPropagation()}
        />
      );
    if (k === "Ext" && spotifyWebURL(e)) {
      const label = tr("Lejátszás a Spotifyon");
      return (
        <button
          className="spotify-source"
          title={label}
          aria-label={label + " · " + e.Title}
          onPointerDown={(event) => event.stopPropagation()}
          onKeyDown={(event) => {
            if (event.key === "Enter" || event.key === " ") event.stopPropagation();
          }}
          onDoubleClick={(event) => event.stopPropagation()}
          onClick={(event) => {
            if (event.detail < 2) activate(e);
          }}
        >
          <SpotifyIcon />
        </button>
      );
    }
    if ((e.Spotify || e.remoteTrack) && k === "Ext")
      return (
        <span className="flex items-center gap-1">
          {e.locals &&
            [...new Set(e.locals.map((row) => row.Ext.toLowerCase()))].map(
              (ext) => (
                <span className="ext" key={ext}>
                  {ext}
                </span>
              ),
            )}
          <span className="spotify-source" title="Spotify" aria-label="Spotify">
            <SpotifyIcon />{" "}
          </span>
        </span>
      );
    if (e.Spotify && (k === "Size" || k === "Folder")) return "";
    if (k === "InitialKey" || k === "BPM") {
      const isKey = k === "InitialKey";
      const value = isKey ? camelot(e.InitialKey) : e.BPM;
      if (!reference || e === reference) return value;
      const match = isKey
        ? keyMatch(reference.InitialKey, e.InitialKey)
        : bpmMatch(reference.BPM, e.BPM);
      if (!match) return value;
      return (
        <span className={"mix-value mix-" + match} title={tr(mixLabels[match])}>
          {value}
        </span>
      );
    }
    if (moveTrack && k === "Artist")
      return (
        <span className="flex items-center gap-1">
          <GripVertical className="track-grip" />
          <span className="truncate">{e.Artist || "—"}</span>
        </span>
      );
    if (moveTrack && k === "Title") return e.Title || e.Name;
    if (k === "Name" && e.Dir)
      return (
        <span className="flex items-center gap-1">
          <FolderFlag entry={e} toggleOptimized={toggleOptimized} />
          <span className="truncate">{e.Name}</span>
        </span>
      );
    if (k === "Type")
      return e.Problem ? (
        <TriangleAlert className="warn" />
      ) : e.Dir ? (
        <Folder className="folder" />
      ) : e.Audio ? (
        <FileMusic className="audio" />
      ) : (
        <File />
      );
    if (k === "Availability") {
      const Icon =
        e.Availability === "Letöltve"
          ? CircleCheck
          : e.Availability === "Csak a felhőben"
            ? Cloud
            : e.Availability === "Részben letöltve"
              ? CircleDashed
              : CircleHelp;
      return (
        <span className="flex items-center gap-2">
          <Icon
            className={
              Icon === CircleCheck ? "audio" : Icon === Cloud ? "folder" : ""
            }
          />
          {tr(e.Availability || "Ismeretlen")}
        </span>
      );
    }
    if (k === "Size") return e.Dir ? "" : size(e.Size);
    if (k === "Ext") return e.Ext && <span className="ext">{e.Ext}</span>;
    return e[k];
  }
  return (
    <div
      className="gridview"
      ref={ref}
      onScroll={(e) => setScroll(e.target.scrollTop)}
    >
      <div
        style={{
          minWidth: fields.reduce(
            (s, k) => s + (k === "Name" && !widths.Name ? 245 : widthFor(k)),
            0,
          ),
        }}
      >
        <div className="headrow" style={{ gridTemplateColumns: template }}>
          {fields.map((k) => (
            <div key={k}>
              {moveTrack ? (
                <span className="playlist-heading">
                  {tr(playlistColumns[k])}
                </span>
              ) : (
                <button
                  onClick={() => setSort([k, sort[0] === k ? -sort[1] : 1])}
                >
                  {tr(columns[k][0])}
                  {sort[0] === k &&
                    (sort[1] > 0 ? <ChevronUp /> : <ChevronDown />)}
                </button>
              )}
              <i onPointerDown={(e) => resize(e, k)} />
            </div>
          ))}
        </div>
        <div style={{ height: rows.length * rowHeight, position: "relative" }}>
          {visible.map((e, i) => (
            <div
              key={e.ID}
              className={cx(
                "entry",
                moveTrack && "playlist-track",
                drag?.from === start + i && "moving",
                (selectedIds.size > 1
                  ? selectedIds.has(e.ID)
                  : selected === start + i) && "selected",
              )}
              style={{
                gridTemplateColumns: template,
                top: (start + i) * rowHeight,
              }}
              onPointerDown={
                moveTrack ? (event) => startDrag(event, start + i) : undefined
              }
              onClick={(event) =>
                select(e.ID, event.ctrlKey, event.shiftKey)
              }
              onDoubleClick={(event) => {
                if (!event.ctrlKey && !event.shiftKey) activate(e);
              }}
              onContextMenu={
                e.Dir || e.Audio || e.Spotify || (rename && !e.Problem)
                  ? (event) => entryMenu(event, e, true)
                  : undefined
              }
            >
              {fields.map((k) => (
                <div
                  key={k}
                  className={k}
                  title={
                    k === "Ext" && e.locals
                      ? e.locals.map((r) => r.Name).join("\n") + "\nSpotify"
                      : message(e.Problem) ||
                        (k === "Availability" ? tr(e[k]) : String(e[k] ?? ""))
                  }
                >
                  {cell(e, k)}
                </div>
              ))}
            </div>
          ))}
          {drag && (
            <div
              className="track-insertion"
              style={{ top: Math.max(0, drag.gap * rowHeight - 2) }}
            />
          )}
        </div>
      </div>
      {!rows.length && (
        <div className="empty">
          <Search />
          {filterText || statusFilter !== "all" || view === "results"
            ? tr("Nincs találat")
            : String(view).startsWith("playlist-")
              ? tr(
                  "A listához a mappákból vagy a találatokból adhatsz zenét jobb kattintással.",
                )
              : filteredOut
                ? tr("A szűrő minden megjeleníthető mappát elrejtett.")
                : tr("Nincs megjeleníthető elem")}
        </div>
      )}
    </div>
  );
}
