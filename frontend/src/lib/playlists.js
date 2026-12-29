import { collate } from "./catalog.js";

export function sortedLists(lists, order) {
  return [...lists].sort(
    (a, b) =>
      (order === "modified" && b.Modified - a.Modified) ||
      collate.compare(a.Name, b.Name),
  );
}

// The playlist ID includes an occurrence number for repeated tracks.
// Only link real track IDs, never local URIs or unavailable placeholders.
export function spotifyWebURL(row) {
  if (!row?.Spotify) return null;
  const match = /^spotify:(?:spotify:track:)?([a-zA-Z0-9]{22}):[1-9]\d*$/.exec(row.ID);
  return match ? "https://open.spotify.com/track/" + match[1] : null;
}

export function trackPath(entry) {
  return entry.Folder.replace(/[\\/]$/, "") + "\\" + entry.Name;
}

const key = (path) => path.replaceAll("/", "\\").toLowerCase();

export function playlistContent(list, rows, remote = null) {
  const available = [],
    missing = [];
  if (list) {
    const byPath = new Map();
    for (const row of rows) {
      if (row.Audio) byPath.set(key(trackPath(row)), row);
    }
    const spotify = new Map((remote ?? []).map((track) => [track.ID, track]));
    for (const path of mixedKeys(list, remote)) {
      if (path.startsWith("spotify:")) {
        const song = spotify.get(path);
        if (song)
          available.push({
            ...song,
            Name: song.Title,
            Spotify: true,
            Folder: "",
          });
        continue;
      }
      const row = byPath.get(key(path));
      if (row) available.push(row);
      else missing.push(path);
    }
  }
  return { available, missing };
}

export function sortPlaylist(rows, mode, remote) {
  if (mode === "manual") return rows;
  const positions = new Map(
    mode === "spotify" ? remote?.map((song, i) => [song.ID, i]) : [],
  );
  const rank = (row) => positions.get(row.remoteTrack?.ID ?? row.ID) ?? positions.size;
  return [...rows].sort(
    (a, b) => rank(a) - rank(b) || collate.compare(a.Name, b.Name),
  );
}

export function filterPlaylist(rows, query) {
  const terms = query.toLowerCase().match(/\S+/g);
  if (!terms) return rows;
  return rows.filter((row) => {
    const text = [row.Artist, row.Title, row.Album].join(" ").toLowerCase();
    return terms.every((term) => text.includes(term));
  });
}

export const playlistColumns = {
  InitialKey: "Kulcs",
  BPM: "BPM",
  Artist: "Előadó",
  Title: "Cím",
  Album: "Album",
  Ext: "Kiterjesztés",
  Length: "Hossz",
  Size: "Méret",
  Folder: "Mappa",
};

// A gap identifies a position between visible rows. Use a track as the
// anchor so unavailable references stay in the persisted playlist.
export function dropPosition(rows, from, gap) {
  if (
    from < 0 ||
    from >= rows.length ||
    gap < 0 ||
    gap > rows.length ||
    gap === from ||
    gap === from + 1
  )
    return null;
  const end = gap === rows.length;
  return {
    action: end ? "after" : "before",
    target: rows[end ? gap - 1 : gap],
  };
}

// Retain inaccessible local rows and, while offline, the last remote positions.
export function mixedKeys(list, remote) {
  const keys = new Map(list.Tracks.map((path) => [key(path), path]));
  for (const track of remote ?? []) keys.set(track.ID, track.ID);
  const ordered = [];
  for (const saved of list.Order ?? []) {
    const id = saved.startsWith("spotify:") ? saved : key(saved);
    if (keys.has(id)) {
      ordered.push(keys.get(id));
      keys.delete(id);
    } else if (remote == null && saved.startsWith("spotify:"))
      ordered.push(saved);
  }
  return ordered.concat([...keys.values()]);
}

export function reorderMixed(list, remote, source, target, action, rows) {
  const order = mixedKeys(list, remote);
  const identity = (value) =>
    value.startsWith("spotify:") ? value : key(value);
  const members = (row) =>
    new Set(
      row.remoteTrack
        ? [row.remoteTrack.ID, ...row.locals.map((r) => key(trackPath(r)))]
        : [row.Spotify ? row.ID : key(trackPath(row))],
    );
  // Start a manual move from the displayed order, keeping unavailable keys.
  if (rows) {
    const ranks = new Map();
    rows.forEach((row, i) => {
      for (const id of members(row)) ranks.set(id, i);
    });
    const rank = (path) => ranks.get(identity(path)) ?? rows.length;
    order.sort((a, b) => rank(a) - rank(b));
  }
  const moving = members(source),
    anchor = members(target);
  const moved = order.filter((v) => moving.has(identity(v)));
  const remaining = order.filter((v) => !moving.has(identity(v)));
  const to = remaining.findIndex((v) => anchor.has(identity(v)));
  if (moved.length !== moving.size || to < 0)
    throw new Error("A szám már nincs a listán.");
  remaining.splice(to + (action === "after" ? 1 : 0), 0, ...moved);
  return remaining;
}
