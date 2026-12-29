import { locale } from "../i18n.js";
import { camelot } from "./camelot.js";

export const columns = {
  InitialKey: ["Kulcs", 82],
  BPM: ["BPM", 78],
  Type: ["T", 40],
  Name: ["Név", 320],
  Availability: ["Állapot", 178],
  Folder: ["Mappa", 360],
  Size: ["Méret", 106],
  Modified: ["Módosítás ideje", 170],
  Ext: ["Kiterjesztés", 108],
  Artist: ["Előadó", 182],
  Title: ["Cím", 195],
  Album: ["Album", 165],
  Length: ["Hossz", 85],
  Year: ["Megjelenés éve", 120],
};
export const musicFields = ["Artist", "Title", "Album", "Length", "Year"];
const collators = {
  "en-US": new Intl.Collator("en-US", { numeric: true, sensitivity: "base" }),
  "hu-HU": new Intl.Collator("hu-HU", { numeric: true, sensitivity: "base" }),
};
export const collate = { compare: (a, b) => collators[locale].compare(a, b) };
export function catalog(data) {
  const rows = data.Entries;
  let bytes = 0,
    files = 0,
    folders = 0;
  for (const e of rows) {
    if (e.Dir) e.states = { local: 0, cloud: 0, unknown: 0 };
    e.children = [];
    e.dirs = [];
    if (!e.ID) {
      continue;
    }
    const p = rows[e.Parent];
    p.children.push(e);

    if (e.Dir) {
      folders++;
      p.dirs.push(e);
    } else {
      bytes += e.Size;
      files++;
    }
  }
  // Parents precede children in the catalog. Count each subtree once.
  for (let i = rows.length - 1; i >= 0; i--) {
    const row = rows[i];
    const parent = rows[row.Parent];
    if (row.Dir) {
      if (row.Problem) row.states.unknown++;
      if (row.children.length) row.Availability = folderStatus(row.states);
      if (parent) {
        for (const key of Object.keys(row.states))
          parent.states[key] += row.states[key];
      }
    } else {
      parent.states[stateKey(row.Availability)]++;
    }
  }
  return { ...data, rows, bytes, files, folders };
}

function stateKey(status) {
  if (status === "Letöltve") return "local";
  if (status === "Csak a felhőben") return "cloud";
  return "unknown";
}

function folderStatus({ local, cloud, unknown }) {
  if (local && cloud) return "Részben letöltve";
  if (unknown) return "Ismeretlen";
  return cloud ? "Csak a felhőben" : "Letöltve";
}

// Downloads and metadata reads can change availability without a rescan.
export function setAvailability(rows, entry, status) {
  if (!status || entry.Availability === status) return;
  const previous = stateKey(entry.Availability);
  entry.Availability = status;
  for (let folder = rows[entry.Parent]; folder; folder = rows[folder.Parent]) {
    folder.states[previous]--;
    folder.states[stateKey(status)]++;
    folder.Availability = folderStatus(folder.states);
  }
}

// Failed reads are omitted by the backend. Leave them eligible for the next visit.
export function applyLocalDetails(rows, data) {
  for (const d of data) {
    const entry = rows[d.ID];
    setAvailability(rows, entry, d.Availability);
    entry.checked = true;
    if (d.Tags) Object.assign(entry, d.Tags);
  }
}

// A refreshed catalog has new row IDs. Resolve the album from its relative path.
export function folderView(lib, target) {
  let row = lib.rows[0];
  const expanded = new Set([row.ID]);
  if (target) {
    for (const name of target.split(/[\\/]/)) {
      const child =
        row.dirs.find((dir) => dir.Name === name) ??
        row.dirs.find((dir) => dir.Name.toLowerCase() === name.toLowerCase());
      if (!child) break;
      row = child;
      expanded.add(row.ID);
    }
  }
  return { folder: row.ID, expanded };
}

// Selection order also determines which row receives keyboard focus.
export function selectRows(rows, previous, id, additive) {
  if (!additive) return [id];
  // Files and folders have different actions. Never select them together.
  const same = (previous || []).filter((key) => rows[key].Dir === rows[id].Dir);
  return same.includes(id) ? same.filter((key) => key !== id) : [...same, id];
}

// Select from one visible row to another, keeping the clicked row focused.
export function selectRange(visible, from, id) {
  const start = visible.findIndex((entry) => entry.ID === from);
  const end = visible.findIndex((entry) => entry.ID === id);
  if (start < 0) return [id];
  const range = visible
    .slice(Math.min(start, end), Math.max(start, end) + 1)
    .filter((entry) => entry.Dir === visible[end].Dir)
    .map((entry) => entry.ID);
  return start > end ? range.reverse() : range;
}

// Folders contribute every track below them, in catalog order.
export function collectTracks(entries) {
  return entries.flatMap((entry) =>
    entry.Dir ? collectTracks(entry.children) : entry.Audio ? [entry] : [],
  );
}

export function searchEntries(rows, query) {
  const terms = query.toLowerCase().match(/\S+/g);
  if (!terms || !rows) return [];
  return rows.filter(
    (entry) =>
      entry.Parent >= 0 && !entry.Problem && matchesTerms(entry, terms),
  );
}

function matchesTerms(entry, terms) {
  const name = entry.Name.toLowerCase();
  let tags;
  return terms.every((term) => {
    if (name.includes(term)) return true;
    if (entry.Dir) return false;
    tags ??= [
      entry.Artist,
      entry.Title,
      entry.Album,
      entry.AlbumArtist,
      entry.CatalogNumber,
      entry.Year,
      entry.Length,
      entry.InitialKey,
      entry.BPM,
      camelot(entry.InitialKey),
      entry.TrackNumber > 0 ? entry.TrackNumber : "",
    ]
      .join(" ")
      .toLowerCase();
    return tags.includes(term);
  });
}

// Spotify separates artists with commas and often uses a dash before remix titles.
export function spotifySearchQuery({ Artist, Title }) {
  const text = [Artist, Title].filter(Boolean).join(" ").trim();
  return text.match(/[\p{L}\p{M}\p{N}]+/gu)?.join(" ") ?? text;
}

export function cleanName(value) {
  return value.replace(/[\x00-\x1f<>:"/\\|?*]/g, "");
}

// Saved names come first. When typing, also offer matching root folders
// created before destination history was available.
export function mainFolderSuggestions(history, dirs, input) {
  const query = input.trim().toLowerCase();
  const names = new Map();
  for (const name of history ?? []) {
    const key = name.toLowerCase();
    if (key.includes(query)) names.set(key, name);
  }
  if (query) {
    for (const dir of dirs) {
      const key = dir.Name.toLowerCase();
      if (!dir.Problem && key.includes(query)) names.set(key, dir.Name);
    }
  }
  return [...names.values()];
}

export function visibleEntries(
  entries,
  hideOptimized,
  query = "",
  status = "all",
) {
  const terms = query.toLowerCase().match(/\S+/g);
  if (!hideOptimized && !terms && status === "all") return entries;
  return entries.filter(
    (entry) =>
      !(hideOptimized && entry.Dir && entry.Optimized) &&
      (status === "all" || stateKey(entry.Availability) === status) &&
      (!terms || matchesTerms(entry, terms)),
  );
}

// Keep the collection root accessible even if it is marked as optimized.
export function visibleFolder(rows, id) {
  let visible = id;
  for (let entry = rows[id]; entry.ID !== 0; entry = rows[entry.Parent]) {
    if (entry.Optimized) visible = entry.Parent;
  }
  return visible;
}
