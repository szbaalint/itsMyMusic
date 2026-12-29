import { tr, message, setLanguage, locale } from "./i18n.js";
import { camelot } from "./lib/camelot.js";
import React, { useState, useEffect, useMemo, useRef } from "react";
import {
  Play,
  Link2,
  Unlink,
  WandSparkles,
  ListMusic,
  Info,
  ListPlus,
  ListMinus,
  Settings as SettingsIcon,
  ArrowUpCircle,
  FolderOpen,
  FolderTree,
  Filter,
  Search,
  ChevronRight,
  ArrowUp,
  ArrowLeft,
  RefreshCw,
  Tags,
  HardDrive,
  Columns3,
  LoaderCircle,
  Keyboard,
  X,
  Sun,
  Moon,
  PanelLeft,
  Download,
} from "lucide-react";
import { cx, count, size, toggled } from "./lib/format.js";
import {
  columns,
  musicFields,
  collate,
  catalog,
  applyLocalDetails,
  setAvailability,
  folderView,
  visibleEntries,
  visibleFolder,
  selectRows,
  selectRange,
  collectTracks,
  searchEntries,
  spotifySearchQuery,
} from "./lib/catalog.js";
import { AudioAnalysis } from "./components/AudioAnalysis.jsx";
import { canAnalyze } from "./lib/localAnalysis.js";
import { Backup } from "./components/Backup.jsx";
import { Brand, IconButton } from "./components/Brand.jsx";
import { PlaylistExport } from "./components/PlaylistExport.jsx";
import { PlaylistPanel, PlaylistPicker } from "./components/Playlists.jsx";
import {
  spotifyWebURL,
  sortPlaylist,
  playlistColumns,
  playlistContent,
  filterPlaylist,
  reorderMixed,
  trackPath,
} from "./lib/playlists.js";
import { pairedRows } from "./lib/pairing.js";
import { TrackLinks } from "./components/TrackLinks.jsx";
import { SpotifyLink } from "./components/SpotifyLink.jsx";
import { Settings } from "./components/Settings.jsx";
import { processTracks } from "./lib/downloads.js";
import { Start } from "./components/Start.jsx";
import { Tree } from "./components/Tree.jsx";
import { FileDetails } from "./components/FileDetails.jsx";
import { FolderMenu } from "./components/FolderMenu.jsx";
import { Player, playable } from "./components/Player.jsx";
import { Grid } from "./components/Grid.jsx";
import { Wizard } from "./wizard/Wizard.jsx";

const api = () => window.go.main.Desktop;
const shortcuts = () => [
  ["↑ ↓", tr("Mozgás")],
  ["PgUp / PgDn", tr("Lapozás")],
  ["Enter", tr("Megnyitás vagy ugrás")],
  ["Backspace", tr("Szülőmappa")],
  ["S", tr("Keresés")],
  ["Tab", tr("Fülváltás")],
  [tr("Ctrl + kattintás"), tr("Elem kijelölése vagy kivétele")],
  [tr("Shift + kattintás"), tr("Tartomány kijelölése")],
  ["I", tr("Kijelölt zenefájl letöltése")],
  ["Shift + I", tr("Összes letöltése")],
  ["M", tr("Címkék")],
  ["F", tr("Fájlok megjelenítése")],
  ["D", tr("Mappaválasztó")],
];
export function App() {
  const [previous, setPrevious] = useState(""),
    [lib, setLib] = useState(null),
    [busy, setBusy] = useState(""),
    [notice, setNotice] = useState("");
  const [light, setLight] = useState(false),
    [side, setSide] = useState(true),
    [menu, setMenu] = useState(""),
    [expanded, setExpanded] = useState(new Set([0]));
  const [requestedFolder, setFolder] = useState(0),
    [folderQuery, setFolderQuery] = useState(""),
    [statusFilter, setStatusFilter] = useState("all"),
    [playlistQuery, setPlaylistQuery] = useState(""),
    [hideOptimized, setHideOptimized] = useState(false),
    [profile, setProfile] = useState(null),
    [tab, setTab] = useState("folders"),
    [wizardOpen, setWizardOpen] = useState(null),
    [context, setContext] = useState(null),
    [editing, setEditing] = useState(null),
    [widths, setWidths] = useState({}),
    [selected, setSelected] = useState({}),
    [query, setQuery] = useState(""),
    [input, setInput] = useState("");
  const [sort, setSort] = useState(["Name", 1]),
    [files, setFiles] = useState(true),
    [music, setMusic] = useState(true),
    [hidden, setHidden] = useState([]),
    [revision, setRevision] = useState(0);
  const searchRef = useRef(null),
    stop = useRef(false);
  useEffect(() => {
    api()
      .Previous()
      .then(setPrevious)
      .catch((e) => setNotice(message(String(e))));
  }, []);
  const [updateVersion, setUpdateVersion] = useState("");
  const [updateRevision, recheckUpdates] = useState(0);
  useEffect(() => {
    let active = true;
    setUpdateVersion("");
    api()
      .CheckForUpdates()
      .then((version) => {
        if (active) setUpdateVersion(version);
      })
      .catch((error) => console.warn(tr("Frissítés ellenőrzése"), error));
    return () => {
      active = false;
    };
  }, [updateRevision]);
  const [panel, setPanel] = useState("library");
  const [lists, setLists] = useState([]);
  const [playlistID, setPlaylistID] = useState("");
  const [order, setOrder] = useState("modified");
  const [picker, setPicker] = useState(null);
  const selectedList = lists.find((list) => list.ID === playlistID);
  const playingList = tab === "playlist" && !!selectedList;
  const [spotifyVersion, refreshSpotify] = useState(0);
  const [spotify, setSpotify] = useState(null);
  const link = playingList ? selectedList.SpotifyURL : "";
  useEffect(() => {
    if (!link) {
      setSpotify(null);
      return;
    }
    let active = true;
    setSpotify({ link, loading: true });
    api()
      .SpotifyTracks(link)
      .then((tracks) => {
        if (active) setSpotify({ link, tracks });
      })
      .catch((error) => {
        if (active) setSpotify({ link, error: message(String(error)) });
      });
    return () => {
      active = false;
    };
  }, [link, playlistID, spotifyVersion]);
  const remote = link && spotify?.link === link ? spotify.tracks : null;
  const { available, missing } = useMemo(
    () => playlistContent(selectedList, lib?.rows ?? [], remote),
    [selectedList, lib, remote],
  );
  const [analysisEntry, setAnalysisEntry] = useState(null);
  const [exportList, setExportList] = useState(null);
  const [pairing, setPairing] = useState(null);
  function saveLinks(song, locals) {
    return changePlaylist(
      "trackLinks",
      playlistID,
      JSON.stringify({ ID: song.ID, Paths: locals.map(trackPath) }),
    );
  }
  function linkActions(entry) {
    const actions = [
      [
        tr("Keresés a katalógusban"),
        Search,
        () => {
          const text = spotifySearchQuery(entry.remoteTrack ?? entry);
          setInput(text);
          search(text);
        },
      ],
      [
        entry.remoteTrack ? tr("Párosítás szerkesztése") : tr("Összekapcsolás"),
        Link2,
        () => setPairing(entry),
      ],
    ];
    if (entry.remoteTrack)
      actions.push([
        tr("Összekapcsolás feloldása"),
        Unlink,
        () =>
          saveLinks(entry.remoteTrack, []).catch((e) =>
            setNotice(message(String(e))),
          ),
      ]);
    return actions;
  }
  function openPlaylist(list) {
    if (playingList && playlistID === list.ID) refreshSpotify((n) => n + 1);
    setPlaylistID(list.ID);
    setTab("playlist");
    setNotice("");
  }
  async function changePlaylist(action, id, value = "", trackID = -1) {
    const next = await api().ChangePlaylist(action, id, value, trackID);
    setLists(next);
    if (action === "delete" && id === playlistID) {
      setPlaylistID("");
      if (tab === "playlist") setTab("folders");
      if (profile?.origin === "playlist")
        setProfile({ ...profile, origin: "folders" });
    }
    return next;
  }
  async function moveTrack(entry, { action, target }) {
    try {
      const order = reorderMixed(
        selectedList, remote, entry, target, action, sortedRows,
      );
      await changePlaylist("order", playlistID, JSON.stringify(order));
      select(entry.ID);
    } catch (error) {
      setNotice(message(String(error)));
    }
  }
  async function removeTrack(path) {
    try {
      await changePlaylist("remove", playlistID, path);
    } catch (error) {
      setNotice(message(String(error)));
    }
  }
  const details = tab === "details";
  const wizard = tab === "wizard";
  const results = tab === "results";
  const filtering = hideOptimized && tab === "folders";
  const folder =
    filtering && lib
      ? visibleFolder(lib.rows, requestedFolder)
      : requestedFolder;
  useEffect(() => {
    if (folder !== requestedFolder) setFolder(folder);
  }, [folder, requestedFolder]);
  const dir = lib?.rows[folder];
  const path = [];
  for (let p = dir; p; p = lib.rows[p.Parent]) path.unshift(p);
  const fields = playingList
    ? Object.keys(playlistColumns)
    : Object.keys(columns).filter(
        (k) =>
          (results || playingList || k !== "Folder") &&
          (music || !musicFields.includes(k)) &&
          !hidden.includes(k),
      );
  const hits = useMemo(
    () => searchEntries(lib?.rows, query),
    [query, lib, revision],
  );
  // Only process tracks in the active folder or result set. A changed
  // view cancels queued batches. The Go side revalidates each file.
  const scope =
    wizard || details
      ? null
      : playingList
        ? available
        : results
          ? hits
          : files
            ? dir?.children
            : null;
  // Refresh matches after tag reads without restarting the same batch queue.
  const scopeKey = scope === hits ? query : scope;
  useEffect(() => {
    if (!lib || busy || !scope) return;
    let cancelled = false;
    const pending = scope.filter(
      (e) => e.Audio && e.Availability === "Letöltve" && !e.checked,
    );
    async function readLocal() {
      for (let start = 0; start < pending.length && !cancelled; start += 12) {
        const batch = pending.slice(start, start + 12);
        try {
          const data = await api().LocalDetails(
            lib.Root,
            batch.map((e) => e.ID),
          );
          if (cancelled) return;
          applyLocalDetails(lib.rows, data);
          setRevision((r) => r + 1);
        } catch (error) {
          if (!cancelled) setNotice(message(String(error)));
          break;
        }
      }
    }
    const timer = setTimeout(readLocal, 160);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [lib, busy, scopeKey]);
  const sortedRows = useMemo(() => {
    if (!dir) return [];
    if (playingList)
      return sortPlaylist(
        pairedRows(available, selectedList.TrackLinks),
        selectedList.Sort,
        remote,
      );
    const [field, direction] = sort;
    const value = (e) =>
      field === "InitialKey"
        ? camelot(e.InitialKey)
        : field === "Type"
          ? e.Ext
          : field === "Length" && e.Length
            ? e.Length.split(":").reduce((n, t) => n * 60 + Number(t), 0)
            : (e[field] ?? "");
    return [...(results ? hits : files ? dir.children : dir.dirs)].sort(
      (a, b) =>
        Number(b.Dir) - Number(a.Dir) ||
        direction * collate.compare(value(a), value(b)),
    );
  }, [
    dir,
    playingList,
    selectedList,
    playingList ? revision : 0,
    available,
    remote,
    results,
    hits,
    locale,
    files,
    sort,
    musicFields.includes(sort[0]) ||
    sort[0] === "InitialKey" ||
    sort[0] === "BPM" ||
    sort[0] === "Availability"
      ? revision
      : 0,
  ]);
  const filterText = playingList
    ? playlistQuery.trim()
    : tab === "folders"
      ? folderQuery.trim()
      : "";
  const status = tab === "folders" ? statusFilter : "all";
  const filterActive = filtering || !!filterText || status !== "all";
  useEffect(() => setFolderQuery(""), [folder, lib?.Root]);
  useEffect(() => setPlaylistQuery(""), [playlistID]);
  useEffect(() => setStatusFilter("all"), [lib?.Root]);
  const rows = useMemo(
    () =>
      playingList
        ? filterPlaylist(sortedRows, filterText)
        : visibleEntries(sortedRows, filtering, filterText, status),
    [
      sortedRows,
      playingList,
      filtering,
      filterText,
      status,
      filterActive ? revision : 0,
    ],
  );
  const hiddenCount = sortedRows.length - rows.length;
  const loc = playingList
    ? "playlist-" + playlistID
    : results
      ? "results"
      : folder;
  const selection = useMemo(() => {
    const ids = selected[loc];
    if (!ids || !hiddenCount) return ids;
    const visible = new Set(rows.map((entry) => entry.ID));
    return ids.filter((id) => visible.has(id));
  }, [selected, loc, hiddenCount, rows]);
  const selectedIds = useMemo(() => new Set(selection), [selection]);
  const multiple = selectedIds.size > 1;
  const index =
    rows.length && selection?.length !== 0
      ? Math.max(
          0,
          rows.findIndex((e) => e.ID === selection?.at(-1)),
        )
      : -1;
  const item = rows[index];
  const lastFolder = useRef(null);
  const anchor = useRef(null);
  function select(id, additive = false, range = false) {
    let ids = [id];
    if (range && !playingList) {
      const from = selectedIds.has(anchor.current) ? anchor.current : item?.ID;
      anchor.current = from;
      ids = selectRange(rows, from, id);
    } else {
      anchor.current = id;
      if (!playingList) ids = selectRows(lib.rows, selection, id, additive);
    }
    setSelected((s) => ({ ...s, [loc]: ids }));
  }
  // The table order, regardless of the order of clicks.
  const selectionInOrder = () =>
    rows.filter((e) => selectedIds.has(e.ID)).map((e) => e.ID);
  const tracksOf = (ids) => [
    ...new Set(collectTracks(ids.map((id) => lib.rows[id]).filter(Boolean))),
  ];
  async function addToPlaylist(list, tracks) {
    const ids = tracks.map((track) => track.ID);
    const next = await changePlaylist("add", list.ID, JSON.stringify(ids));
    const added =
      next.find((l) => l.ID === list.ID).Tracks.length - list.Tracks.length;
    const skipped = tracks.length - added;
    setNotice(
      [
        tr("Hozzáadva:") + " " + list.Name,
        tracks.length > 1 && count(added) + " " + tr("szám", added),
        skipped > 0 && tr("Már a listán volt:") + " " + count(skipped),
      ]
        .filter(Boolean)
        .join(" · "),
    );
  }
  async function createPlaylist(name, [first, ...rest]) {
    const list = (await changePlaylist("create", "", name, first.ID)).at(-1);
    if (rest.length)
      await changePlaylist(
        "add",
        list.ID,
        JSON.stringify(rest.map((track) => track.ID)),
      );
    setPanel("lists");
    setSide(true);
    setNotice(tr("Hozzáadva:") + " " + name);
  }
  const toggle = (id) => setExpanded((old) => toggled(old, id));
  const contextTracks = context ? tracksOf(context.ids) : [];
  function entryMenu(event, entry, inGrid = false) {
    event.preventDefault();
    if (busy || menu) return;
    const ids =
      inGrid && selectedIds.has(entry.ID) ? selectionInOrder() : [entry.ID];
    if (inGrid && !selectedIds.has(entry.ID)) select(entry.ID);
    setContext({ entry, ids, inGrid, x: event.clientX, y: event.clientY });
  }
  // Folders use the default actions of the menu.
  function contextActions({ entry, ids }) {
    if (entry.Spotify) {
      const actions = linkActions(entry);
      if (spotifyWebURL(entry))
        actions.unshift([tr("Lejátszás a Spotifyon"), Play, () => playTrack(entry)]);
      return actions;
    }
    if (!entry.Audio) return undefined;
    if (ids.length > 1) return [];
    const actions = entry.remoteTrack ? linkActions(entry) : [];
    if (playable(entry))
      actions.push([tr("Lejátszás"), Play, () => playTrack(entry)]);
    const local = (entry.locals ?? [entry]).find(canAnalyze);
    if (local)
      actions.push([tr("BPM és hangnem elemzése"), WandSparkles, () => setAnalysisEntry(local)]);
    actions.push([tr("Részletek"), Info, () => inspect(entry)]);
    return actions;
  }
  async function rename(entry, name) {
    if (busy || name === entry.Name) {
      setEditing(null);
      return;
    }
    setBusy(tr("Átnevezés…"));
    setNotice("");
    try {
      const warning = await api().Rename(entry.ID, name);
      setEditing(null);
      const target = path
        .slice(1)
        .map((row) => row.Name)
        .join("/");
      await open("refresh", message(warning), target, name);
    } catch (error) {
      setNotice(message(String(error)));
    } finally {
      setBusy("");
    }
  }
  async function explore(entry) {
    try {
      await api().ExploreFolder(entry.ID);
    } catch (e) {
      setNotice(
        tr("A mappa megnyitása nem sikerült:") + " " + message(String(e)),
      );
    }
  }
  async function removeFolder(ids) {
    if (busy) return;
    setBusy(tr("Mappák ellenőrzése…"));
    const target = path
      .slice(1)
      .map((row) => row.Name)
      .join("/");
    try {
      const deleted = await api().DeleteFolders(ids);
      if (deleted) {
        await open(
          "refresh",
          tr("Törölt mappák:") + " " + count(deleted),
          target,
        );
      }
    } catch (error) {
      await open(
        "refresh",
        tr("A törlés nem sikerült:") + " " + message(String(error)),
        target,
      );
    } finally {
      setBusy("");
    }
  }
  function go(id, focus) {
    const entry = lib.rows[id];
    if (!entry || !entry.Dir) return;
    if (hideOptimized && visibleFolder(lib.rows, id) !== id) {
      setHideOptimized(false);
    }
    const s = new Set(expanded);
    for (let p = entry; p; p = lib.rows[p.Parent]) s.add(p.ID);
    setExpanded(s);
    lastFolder.current = id;
    setFolder(id);
    setTab("folders");
    setNotice(message(entry.Problem));
    if (focus != null) setSelected((prev) => ({ ...prev, [id]: [focus] }));
  }
  function closeDetails() {
    setTab(
      profile.origin === "wizard" && !wizardOpen ? "folders" : profile.origin,
    );
    setProfile(null);
  }
  async function toggleOptimized(entry) {
    const enabled = !entry.Optimized;
    try {
      await api().SetOptimized(entry.ID, enabled);
      entry.Optimized = enabled;
      setRevision((n) => n + 1);
    } catch (error) {
      setNotice(
        tr("A mappajelölés mentése sikertelen:") + " " + message(String(error)),
      );
    }
  }
  const [track, setTrack] = useState(null);
  const playbackRequest = useRef(0);
  function closePlayer() {
    playbackRequest.current++;
    setTrack(null);
    api()
      .StopPlayback()
      .catch((e) => setNotice(message(String(e))));
  }
  async function playTrack(row, audition = false) {
    if (row?.Spotify) {
      const url = spotifyWebURL(row);
      if (!url) return setNotice(tr("Ez a szám nem érhető el a Spotify Web Playerben."));
      if (track) closePlayer();
      setSide(true);
      setTrack({ entry: row, spotifyURL: url, key: ++playbackRequest.current });
      return;
    }
    const entry = playable(row);
    if (!entry) return inspect(row);
    const key = ++playbackRequest.current;
    if (!audition) setSide(true);
    setTrack({ entry: row, audition, key });
    try {
      const info = await api().PlayTrack(entry.ID, trackPath(entry));
      if (key !== playbackRequest.current) return;
      if (!info.URL) return;
      if (info.Artist) entry.Artist = info.Artist;
      if (info.Title) entry.Title = info.Title;
      setAvailability(lib.rows, entry, info.Availability);
      setRevision((r) => r + 1);
      setTrack({ entry: row, audition, key, info });
    } catch (error) {
      if (key === playbackRequest.current)
        setTrack({ entry: row, audition, key, error: message(String(error)) });
    }
  }
  async function inspect(entry) {
    if (entry.Spotify) return;
    entry = entry.locals?.[0] ?? entry;
    if (entry.Dir) return activate(entry);
    if (entry.Problem) return setNotice(message(entry.Problem));
    const request = { entry, origin: details ? profile.origin : tab };
    setProfile(request);
    setTab("details");
    try {
      const info = await api().Inspect(entry.ID);
      setAvailability(lib.rows, entry, info.Availability);
      if (info.Report && !info.Report.Warning) {
        Object.assign(entry, info.Report.Tags);
        entry.checked = true;
      }
      setRevision((r) => r + 1);
      // A late download must never replace a newer file or reopen a closed tab.
      setProfile((current) =>
        current === request ? { ...request, info } : current,
      );
    } catch (error) {
      setProfile((current) =>
        current === request
          ? { ...request, error: message(String(error)) }
          : current,
      );
    }
  }
  function activate(e) {
    if (!e || e.Spotify) return;
    if (e.Dir) {
      if (results) setFiles(true);
      go(e.ID);
    } else if (results || playingList) {
      setFiles(true);
      go(e.Parent, e.ID);
    }
  }
  function up() {
    if (results || playingList) setTab("folders");
    else if (folder) go(dir.Parent, folder);
  }
  function search(text) {
    setQuery(text);
    setTab("results");
    setSelected((s) => ({ ...s, results: undefined }));
  }
  async function open(mode, summary = "", target = "", renamed = "") {
    if (busy) return;
    setBusy(
      mode === "choose" ? tr("Mappaválasztás…") : tr("Katalógus beolvasása…"),
    );
    setNotice("");
    try {
      const data = await api().Open(mode);
      if (!data) return;
      const next = catalog(data);
      try {
        setLists(await api().Playlists());
      } catch (error) {
        setLists([]);
        data.Warning = [data.Warning, message(String(error))]
          .filter(Boolean)
          .join(" · ");
      }
      setPlaylistID("");
      setPicker(null);
      setProfile(null);
      lastFolder.current = null;
      setLib(next);
      setPrevious(data.Root);
      const view = folderView(next, target);
      setExpanded(view.expanded);
      setTab("folders");
      setWizardOpen(null);
      setFolder(view.folder);
      setEditing(null);
      const updated =
        renamed &&
        next.rows[view.folder].children.find((row) => row.Name === renamed);
      setSelected(updated ? { [view.folder]: [updated.ID] } : {});
      setQuery("");
      setInput("");
      if (!renamed) setFiles(true);
      setNotice([summary, message(data.Warning)].filter(Boolean).join(" · "));
    } catch (e) {
      setNotice([summary, message(String(e))].filter(Boolean).join(" · "));
    } finally {
      setBusy("");
    }
  }
  function stopDownloads() {
    stop.current = true;
    api()
      .CancelDownloads()
      .catch((e) => setNotice(message(String(e))));
  }
  async function tags(all) {
    if (busy || !lib || (all && (results || playingList))) return;
    const tracks = all
      ? dir.children.filter((e) => e.Audio)
      : item?.Audio
        ? [item.locals?.[0] ?? item]
        : [];
    if (!tracks.length) {
      setNotice(tr("Nincs kijelölt zenefájl."));
      return;
    }
    let failures = 0,
      done = 0,
      found = 0;
    stop.current = false;
    setMusic(true);
    setNotice("");
    setBusy(tr("Letöltés · 0 /") + " " + tracks.length);
    try {
      const limit = all ? await api().DownloadLimit() : 1;
      await processTracks(
        tracks,
        limit,
        () => stop.current,
        async (e) => {
          try {
            const t = await api().ReadTags(e.ID);
            setAvailability(lib.rows, e, t.Availability);
            e.checked = true;
            Object.assign(e, t.Tags);
            if (t.Tags && Object.values(t.Tags).some(Boolean)) found++;
          } catch {
            if (stop.current) return;
            failures++;
          }
          done++;
          setBusy(tr("Letöltés ·") + " " + done + " / " + tracks.length);
        },
      );
    } catch (error) {
      setNotice(message(String(error)));
      return;
    } finally {
      setBusy("");
    }
    setRevision((v) => v + 1);
    setNotice(
      tr("Feldolgozva:") +
        " " +
        done +
        " · " +
        tr("Adatokkal:") +
        " " +
        found +
        " · " +
        tr("Hiba:") +
        " " +
        failures,
    );
  }
  useEffect(() => {
    function key(e) {
      if (
        document.querySelector("dialog[open]") ||
        e.target.closest?.(".mini-player, .folder-filter")
      )
        return;
      if (picker) {
        if (e.key === "Escape") setPicker(null);
        return;
      }

      if (e.ctrlKey || e.altKey || e.metaKey || e.isComposing) return;
      const k = e.key.toLowerCase();
      if (busy) {
        if (k === "escape") stopDownloads();
        return;
      }
      if (context) {
        if (k === "escape") setContext(null);
        return;
      }
      if (menu) {
        if (k === "escape") setMenu("");
        return;
      }
      if (!lib) {
        if (e.target.tagName === "BUTTON" && k === "enter") return;
        if (k === "enter" || k === "escape" || k === "d") {
          e.preventDefault();
          open(k === "enter" && previous ? "previous" : "choose");
        }
        return;
      }
      if (e.target === searchRef.current) {
        if (k === "escape") {
          setTab("folders");
          e.target.blur();
          return;
        }
        if (k === "enter") {
          search(input);
          e.target.blur();
          return;
        }
        if (k !== "tab") return;
        e.target.blur();
      }
      if (k === "tab" && !e.target.closest?.(".wizard")) {
        e.preventDefault();
        const tabs = ["folders", "results"];
        if (selectedList) tabs.push("playlist");
        if (profile) tabs.push("details");
        if (wizardOpen) tabs.push("wizard");
        setTab(
          tabs[
            (tabs.indexOf(tab) + (e.shiftKey ? -1 : 1) + tabs.length) %
              tabs.length
          ],
        );
        return;
      }
      if (details && k === "escape") closeDetails();
      if (wizard || details) return;
      const page = Math.max(
        1,
        Math.floor(
          ((document.querySelector(".gridview")?.clientHeight || 400) - 36) /
            38,
        ),
      );
      const steps = {
        arrowup: -1,
        arrowdown: 1,
        pageup: -page,
        pagedown: page,
      };
      if (k in steps) {
        const row =
          rows[Math.max(0, Math.min(rows.length - 1, index + steps[k]))];
        if (row) select(row.ID);
      } else
        switch (k) {
          case "s":
            searchRef.current.focus();
            searchRef.current.select();
            break;
          case "enter":
            if (!multiple && !e.repeat && item?.Spotify) playTrack(item);
            else if (!multiple) activate(item);
            break;
          case "arrowright":
            if (!multiple) activate(item);
            break;
          case "arrowleft":
          case "backspace":
            up();
            break;
          case "i":
            if (!e.repeat) tags(e.shiftKey);
            break;
          case "m":
            if (!playingList) setMusic((v) => !v);
            break;
          case "f":
            if (!results && !playingList) setFiles((v) => !v);
            break;
          case "d":
            open("choose");
            break;
          case "escape":
            setNotice("");
            break;
          default:
            return;
        }
      e.preventDefault();
    }
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  });
  async function installUpdate() {
    if (busy) return;
    setNotice("");
    setBusy(tr("Frissítés letöltése és a telepítő indítása…"));
    try {
      await api().InstallUpdate();
    } catch (error) {
      setNotice(message(String(error)));
      setBusy("");
    }
  }
  const settingsButton = (
    <div className="flex items-center gap-2">
      {lib && <Backup key={lib.Root} library={lib} disabled={!!busy} />}
      {updateVersion && (
        <button
          className="primary whitespace-nowrap"
          title={`${tr("Frissítés érhető el (")}${updateVersion}${tr(") – Telepítő letöltése és indítása")}`}
          disabled={!!busy}
          onClick={installUpdate}
        >
          <ArrowUpCircle /> {tr("Frissítés")} {updateVersion}
        </button>
      )}
      <IconButton
        icon={SettingsIcon}
        label={tr("Beállítások")}
        onClick={() => setMenu("settings")}
      />
    </div>
  );
  const theme = (
    <IconButton
      icon={light ? Moon : Sun}
      label={tr("Téma váltása")}
      onClick={() => setLight(!light)}
    />
  );
  return (
    <div className={cx("app", light && "light")}>
      {!lib ? (
        <Start
          previous={previous}
          open={open}
          settingsButton={settingsButton}
        />
      ) : (
        <>
          <header>
            <Brand />
            <label className="search">
              <Search />
              <input
                ref={searchRef}
                value={input}
                placeholder={tr("Fájlok, mappák és címkék keresése…")}
                onChange={(e) => {
                  setInput(e.target.value);
                  search(e.target.value);
                }}
              />
              {input ? (
                <IconButton
                  icon={X}
                  label={tr("Keresés törlése")}
                  onClick={() => {
                    setInput("");
                    setQuery("");
                    setTab("folders");
                  }}
                />
              ) : (
                <kbd>S</kbd>
              )}
            </label>
            <div className="flex items-center gap-2">
              <IconButton
                icon={Keyboard}
                label={tr("Billentyűparancsok")}
                onClick={() => setMenu("keys")}
              />
              {settingsButton}
              {theme}
              <button className="primary" onClick={() => open("choose")}>
                <FolderOpen />
                {tr("Mappa választása")}
              </button>
            </div>
          </header>
          <main>
            <aside style={side ? undefined : { display: "none" }}>
              <div
                className="side-tabs"
                role="tablist"
                aria-label={tr("Oldalsáv nézete")}
              >
                <button
                  role="tab"
                  aria-selected={panel === "library"}
                  className={panel === "library" ? "on" : ""}
                  onClick={() => setPanel("library")}
                >
                  {tr("Könyvtár")}
                </button>
                <button
                  role="tab"
                  aria-selected={panel === "lists"}
                  className={panel === "lists" ? "on" : ""}
                  onClick={() => setPanel("lists")}
                >
                  {tr("Lejátszási listák")}
                </button>
              </div>
              {panel === "lists" ? (
                <PlaylistPanel
                  lists={lists}
                  current={playlistID}
                  open={openPlaylist}
                  change={changePlaylist}
                  order={order}
                  setOrder={setOrder}
                />
              ) : (
                <>
                  <div className="section">
                    <span>{tr("KÖNYVTÁR")}</span>
                    <IconButton
                      icon={RefreshCw}
                      label={tr("Újraolvasás")}
                      onClick={() => open("refresh")}
                    />
                  </div>
                  <div className="tree">
                    <Tree
                      entry={lib.rows[0]}
                      hideOptimized={filtering}
                      toggleOptimized={toggleOptimized}
                      {...{
                        expanded,
                        toggle,
                        go,
                        entryMenu,
                        current: folder,
                      }}
                    />
                  </div>
                </>
              )}
              {track && !track.audition && (
                <Player key={track.key} track={track} close={closePlayer} />
              )}
              <div className="disk">
                <HardDrive />
                <span title={lib.Root}>{lib.Root}</span>
              </div>
            </aside>
            <section>
              <div className="tabs">
                <div className="tab-list">
                  <IconButton
                    icon={PanelLeft}
                    label={tr("Oldalsáv")}
                    onClick={() => setSide(!side)}
                  />
                  <button
                    className={tab === "folders" ? "active" : ""}
                    onClick={() => setTab("folders")}
                  >
                    <FolderTree />
                    {tr("Mappák")}
                  </button>
                  <button
                    className={results ? "active" : ""}
                    onClick={() => setTab("results")}
                  >
                    <Search />
                    {tr("Találatok")} <b>{hits.length}</b>
                  </button>
                  {selectedList && (
                    <button
                      className={playingList ? "active" : ""}
                      title={selectedList.Name}
                      onClick={() => openPlaylist(selectedList)}
                    >
                      <ListMusic />
                      <span className="details-filename">
                        {selectedList.Name}
                      </span>
                    </button>
                  )}
                  {profile && (
                    <button
                      className={details ? "active" : ""}
                      title={profile.entry.Name}
                      onClick={() => setTab("details")}
                    >
                      {tr("Részletek")}{" "}
                      <span className="details-filename">
                        {profile.entry.Name}
                      </span>
                    </button>
                  )}
                  <kbd>Tab</kbd>
                </div>
                <button
                  className={cx("wizard-tab", wizard && "active")}
                  onClick={() => {
                    if (!wizardOpen)
                      setWizardOpen({
                        folders: [lastFolder.current ?? folder],
                        key: (wizardOpen?.key ?? 0) + 1,
                      });
                    setTab("wizard");
                  }}
                >
                  <WandSparkles /> {tr("Optimalizáció")}
                </button>
              </div>
              {wizardOpen && (
                <Wizard
                  key={wizardOpen.key}
                  initialFolders={wizardOpen.folders}
                  audition={track?.audition ? track : null}
                  listen={(row) => playTrack(row, true)}
                  closePlayer={closePlayer}
                  lib={lib}
                  active={wizard}
                  inspect={inspect}
                  desktop={api()}
                  setBusy={setBusy}
                  onSaved={(result) => {
                    if (result.Saved) setProfile(null);
                  }}
                  onApplied={async (result) => {
                    setWizardOpen(null);
                    setProfile(null);
                    setTab("folders");
                    const summary =
                      tr("Áthelyezve:") +
                      " " +
                      count(result.Moved) +
                      (" " + tr("fájl", result.Moved)) +
                      (result.Error
                        ? " " +
                          tr("· A művelet leállt.") +
                          " " +
                          message(result.Error)
                        : "");
                    await open(
                      "refresh",
                      [summary, message(result.Warning)]
                        .filter(Boolean)
                        .join(" · "),
                      result.Folder,
                    );
                  }}
                  onFinish={async (saved) => {
                    setWizardOpen(null);
                    setTab("folders");
                    if (saved?.Saved)
                      await open(
                        "refresh",
                        tr("Módosított fájlok:") + " " + count(saved.Saved),
                        path
                          .slice(1)
                          .map((row) => row.Name)
                          .join("/"),
                      );
                  }}
                />
              )}
              {details && (
                <FileDetails
                  key={profile.entry.ID}
                  profile={profile}
                  openFolder={async () => {
                    try {
                      await api().OpenContainingFolder(profile.entry.ID);
                    } catch (error) {
                      setNotice(
                        tr("A mappa megnyitása nem sikerült:") +
                          " " +
                          message(String(error)),
                      );
                    }
                  }}
                  close={closeDetails}
                  retry={() => inspect(profile.entry)}
                />
              )}
              {!wizard && !details && (
                <>
                  <div className="folder-header">
                    <div className="crumbs">
                      <IconButton
                        icon={results || playingList ? ArrowLeft : ArrowUp}
                        disabled={!playingList && !results && !folder}
                        label={tr("Vissza")}
                        onClick={up}
                      />
                      {playingList ? (
                        <>
                          <strong
                            className="truncate"
                            title={selectedList.Name}
                          >
                            {selectedList.Name} ·{" "}
                            {selectedList.Tracks.length + (remote?.length ?? 0)}{" "}
                            {tr(
                              "szám",
                              selectedList.Tracks.length +
                                (remote?.length ?? 0),
                            )}
                          </strong>
                          <select
                            className="playlist-sort"
                            aria-label={tr("Rendezés")}
                            value={selectedList.Sort || "filename"}
                            onChange={(e) =>
                              changePlaylist("sort", playlistID, e.target.value)
                                .catch((error) => setNotice(message(String(error))))
                            }
                          >
                            {selectedList.Sort === "manual" && (
                              <option value="manual">{tr("Kézi sorrend")}</option>
                            )}
                            <option value="filename">{tr("Fájlnév szerint")}</option>
                            {link && (
                              <option value="spotify">{tr("Spotify-lista sorrendje")}</option>
                            )}
                          </select>
                          <button
                            disabled={!!link && (spotify?.link !== link || spotify.loading)}
                            onClick={() => setExportList({
                              id: playlistID,
                              name: selectedList.Name,
                              rows: sortedRows,
                              missing: missing.length,
                              offline: !!link && !remote,
                            })}
                          >
                            <Download />
                            {tr("Export")}
                          </button>
                          <SpotifyLink
                            key={selectedList.ID}
                            list={selectedList}
                            change={changePlaylist}
                          />
                        </>
                      ) : results ? (
                        <strong>
                          {query ? tr("„") + query + "”" : tr("Keresés")} ·{" "}
                          {hits.length} {tr("találat", hits.length)}
                        </strong>
                      ) : (
                        path.map((e) => (
                          <React.Fragment key={e.ID}>
                            <ChevronRight />
                            <button
                              onContextMenu={(event) => entryMenu(event, e)}
                              onClick={() => go(e.ID)}
                            >
                              {e.Name}
                            </button>
                          </React.Fragment>
                        ))
                      )}
                    </div>
                  </div>
                  {link &&
                    spotify?.link === link &&
                    (spotify.loading || spotify.error) && (
                      <div className="spotify-status" role="status">
                        {spotify.loading ? (
                          <>
                            <LoaderCircle className="animate-spin" />
                            {tr("Spotify-számok betöltése…")}
                          </>
                        ) : (
                          <>
                            {spotify.error}
                            <button
                              onClick={() => refreshSpotify((n) => n + 1)}
                            >
                              {tr("Újra")}
                            </button>
                            <button onClick={() => setMenu("settings")}>
                              {tr("Beállítások")}
                            </button>
                          </>
                        )}
                      </div>
                    )}
                  {playingList && missing.length > 0 && (
                    <details className="playlist-missing">
                      <summary>
                        {missing.length}{" "}
                        {tr(
                          "szám nem érhető el ebben a gyűjteményben",
                          missing.length,
                        )}
                      </summary>
                      {missing.map((path) => (
                        <div key={path} className="flex items-center gap-2">
                          <IconButton
                            icon={ListMinus}
                            label={tr("Eltávolítás a listáról:") + " " + path}
                            onClick={() => removeTrack(path)}
                          />
                          <span className="truncate" title={path}>
                            {path}
                          </span>
                        </div>
                      ))}
                    </details>
                  )}
                  {(tab === "folders" || playingList) && (
                    <div
                      className={cx("folder-filter", filterActive && "active")}
                    >
                      <label className="search">
                        <Filter aria-hidden="true" />
                        <input
                          type="search"
                          aria-label={
                            playingList
                              ? tr("Szűrés a lejátszási listában")
                              : tr("Szűrés az aktuális mappában")
                          }
                          placeholder={
                            playingList
                              ? tr("Előadó, cím vagy album…")
                              : tr("Szűrés a mappában…")
                          }
                          value={playingList ? playlistQuery : folderQuery}
                          onChange={(event) =>
                            (playingList ? setPlaylistQuery : setFolderQuery)(
                              event.target.value,
                            )
                          }
                        />
                      </label>
                      {!playingList && (
                        <>
                          <label className="flex items-center gap-2">
                            {tr("Állapot")}
                            <select
                              value={statusFilter}
                              onChange={(event) =>
                                setStatusFilter(event.target.value)
                              }
                            >
                              <option value="all">{tr("Összes")}</option>
                              <option value="cloud">
                                {tr("Csak a felhőben")}
                              </option>
                              <option value="local">{tr("Letöltve")}</option>
                            </select>
                          </label>
                          <label className="flex items-center gap-2 cursor-pointer">
                            <input
                              type="checkbox"
                              checked={hideOptimized}
                              onChange={(event) =>
                                setHideOptimized(event.target.checked)
                              }
                            />
                            {tr("Optimalizált mappák szűrése")}
                          </label>
                        </>
                      )}
                      {filterActive && (
                        <span aria-live="polite">
                          {hiddenCount} {tr("rejtve")}
                        </span>
                      )}
                    </div>
                  )}
                  <div
                    className={cx("tools", tab === "folders" && "justify-end")}
                  >
                    {playingList ? (
                      <span className="playlist-hint">
                        {tr(
                          "A sorrend módosításához húzd a számot a kívánt helyre.",
                        )}
                      </span>
                    ) : (
                      <button
                        className={music ? "on" : ""}
                        aria-pressed={music}
                        onClick={() => setMusic(!music)}
                      >
                        <Tags />
                        {tr("Címkék")}
                        <kbd>M</kbd>
                      </button>
                    )}
                    <button
                      disabled={!item?.Audio}
                      title={tr(
                        "A kijelölt zenefájl letöltése és címkéinek beolvasása",
                      )}
                      onClick={() => tags(false)}
                    >
                      <Download />
                      {tr("Letöltés")}
                      <kbd>I</kbd>
                    </button>
                    <IconButton
                      icon={ListPlus}
                      label={tr("Hozzáadás lejátszási listához")}
                      disabled={!item?.Audio}
                      onClick={() =>
                        setPicker(
                          tracksOf(multiple ? selectionInOrder() : [item.ID]),
                        )
                      }
                    />
                    {playingList && (
                      <IconButton
                        icon={ListMinus}
                        label={tr("Eltávolítás a listáról")}
                        disabled={!item?.Audio}
                        onClick={() => removeTrack(trackPath(item))}
                      />
                    )}
                    {!results && !playingList && (
                      <button
                        title={tr(
                          "Az aktuális mappa összes támogatott zenefájljának letöltése",
                        )}
                        disabled={!dir.children.some((e) => e.Audio)}
                        onClick={() => tags(true)}
                      >
                        <Download />
                        {tr("Összes letöltése")}
                        <kbd>Shift I</kbd>
                      </button>
                    )}
                    {!playingList && (
                      <IconButton
                        label={tr("Oszlopok")}
                        icon={Columns3}
                        onClick={() => setMenu("columns")}
                        className={results ? "ml-auto" : ""}
                      />
                    )}
                  </div>
                  <Grid
                    {...{
                      widths,
                      setWidths,
                      rows,
                      fields,
                      select: (id, additive, range) => {
                        if (!playingList && lib.rows[id]?.Dir)
                          lastFolder.current = id;
                        select(id, additive, range);
                      },
                      activate: playTrack,
                      editing,
                      cancelRename: () => setEditing(null),
                      rename: tab === "folders" ? rename : undefined,
                      moveTrack: playingList ? moveTrack : undefined,
                      toggleOptimized,
                      entryMenu,
                      selectedIds,
                      sort,
                      setSort,
                    }}
                    filterText={filterText}
                    statusFilter={status}
                    filteredOut={hiddenCount}
                    selected={index}
                    view={loc}
                  />
                </>
              )}
            </section>
          </main>
          <footer>
            <span className="dot" /> {count(lib.folders)}{" "}
            {tr("mappa", lib.folders)} <em /> {count(lib.files)}{" "}
            {tr("fájl", lib.files)} <em /> {size(lib.bytes)}{" "}
            {!wizard && !details && (
              <>
                <span
                  className="ml-auto truncate"
                  title={
                    multiple ? undefined : message(item?.Problem) || item?.Name
                  }
                >
                  {multiple
                    ? count(selectedIds.size) +
                      " " +
                      tr(item?.Dir ? "mappa kijelölve" : "fájl kijelölve")
                    : message(item?.Problem) || item?.Name}
                </span>
                <em />
                {index + 1} / {rows.length}
              </>
            )}
          </footer>
        </>
      )}
      {picker && (
        <PlaylistPicker
          tracks={picker}
          lists={lists}
          close={() => setPicker(null)}
          add={(list) => addToPlaylist(list, picker)}
          create={(name) => createPlaylist(name, picker)}
          remove={
            playingList && picker.length === 1 && available.includes(picker[0])
              ? () =>
                  changePlaylist("remove", playlistID, trackPath(picker[0]))
              : null
          }
        />
      )}
      {analysisEntry && (
        <AudioAnalysis
          jobs={[{ entry: analysisEntry }]}
          close={(values) => {
            if (values) {
              Object.assign(analysisEntry, values);
              setRevision((n) => n + 1);
              setNotice(tr("A kijelölt címkék mentése sikerült."));
            }
            setAnalysisEntry(null);
          }}
        />
      )}
      {exportList && (
        <PlaylistExport
          snapshot={exportList}
          save={(...args) => api().ExportPlaylist(...args)}
          close={(path) => {
            setExportList(null);
            if (path) setNotice(tr("Exportálva:") + " " + path);
          }}
        />
      )}
      {pairing && (
        <TrackLinks
          entry={pairing}
          rows={rows}
          save={saveLinks}
          close={() => setPairing(null)}
        />
      )}
      {context && (
        <FolderMenu
          context={context}
          actions={contextActions(context)}
          addToList={
            contextTracks.length ? () => setPicker(contextTracks) : undefined
          }
          rename={
            context.inGrid && tab === "folders" && !context.entry.Problem
              ? () => {
                  setNotice("");
                  setEditing(context.entry);
                }
              : undefined
          }
          dismiss={setContext}
          open={(entry) => go(entry.ID)}
          explore={explore}
          optimize={(ids) => {
            setWizardOpen({
              folders: ids,
              key: (wizardOpen?.key ?? 0) + 1,
            });
            setTab("wizard");
          }}
          remove={removeFolder}
        />
      )}
      {menu === "settings" && (
        <Settings
          desktop={api()}
          close={() => setMenu("")}
          onSaved={(language) => {
            setLanguage(language);
            recheckUpdates((n) => n + 1);
          }}
          onSpotifyChange={() => {
            if (track?.spotifyURL) closePlayer();
            refreshSpotify((n) => n + 1);
          }}
        />
      )}
      {menu && menu !== "settings" && (
        <div className="overlay" onClick={() => setMenu("")}>
          <div className="dialog" onClick={(e) => e.stopPropagation()}>
            <div className="flex items-center justify-between mb-3">
              <h2>
                {menu === "keys"
                  ? tr("Billentyűparancsok")
                  : tr("Látható oszlopok")}
              </h2>
              <IconButton
                icon={X}
                label={tr("Bezárás")}
                onClick={() => setMenu("")}
              />
            </div>
            {menu === "keys"
              ? shortcuts().map(([key, label]) => (
                  <p key={key}>
                    {label}
                    <kbd>{key}</kbd>
                  </p>
                ))
              : Object.keys(columns)
                  .filter(
                    (k) =>
                      k !== "Name" &&
                      (results || playingList || k !== "Folder"),
                  )
                  .map((k) => (
                    <label key={k}>
                      <input
                        type="checkbox"
                        checked={!hidden.includes(k)}
                        onChange={() => {
                          if (musicFields.includes(k)) setMusic(true);
                          setHidden(
                            hidden.includes(k)
                              ? hidden.filter((x) => x !== k)
                              : [...hidden, k],
                          );
                        }}
                      />
                      {tr(columns[k][0])}
                    </label>
                  ))}
          </div>
        </div>
      )}
      {busy && (
        <div className="overlay">
          <div className="dialog flex items-center gap-3">
            <LoaderCircle className="animate-spin" />
            <span className="truncate">{busy}</span>
            {busy.startsWith(tr("Letöltés ·") + " ") && (
              <button onClick={stopDownloads}>
                {tr("Leállítás")}
              </button>
            )}
          </div>
        </div>
      )}
      {notice && (
        <div className="notice" role="status">
          {notice}
          <IconButton
            icon={X}
            label={tr("Bezárás")}
            onClick={() => setNotice("")}
          />
        </div>
      )}
    </div>
  );
}
