import { trackPath } from "./playlists.js";

function normalize(text = "") {
  return text
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/\b(?:feat(?:uring)?|ft)\b/g, "")
    .replace(/[^\p{L}\p{N}]/gu, "");
}

function identity(row) {
  const parts =
    row.Audio &&
    row.Name.replace(/\.[^.]+$/, "")
      .replace(/^\d{1,3}[. )_-]+/, "")
      .split(/\s+[-–—]\s+/);
  const artist = normalize(row.Artist || (parts?.length > 1 ? parts[0] : ""));
  const title = normalize(
    (
      row.Title || (parts?.length > 1 ? parts.slice(1).join(" - ") : "")
    ).replace(/\boriginal mix\b/i, ""),
  );
  return artist && title ? { artist, title } : null;
}

// Allow one typo in longer titles, but keep version names and numbers distinct.
function near(a, b) {
  if (a.length > b.length) return near(b, a);
  if (
    a.length < 8 ||
    b.length - a.length > 1 ||
    a.replace(/\D/g, "") !== b.replace(/\D/g, "")
  )
    return false;
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  return a.slice(i + Number(a.length === b.length)) === b.slice(i + 1);
}

export function pairedRows(rows, links = {}) {
  const remote = rows.filter((r) => r.Spotify);
  if (!remote.length) return rows;
  const byArtist = new Map(),
    manual = new Map(),
    groups = new Map();
  for (const song of remote) {
    if (Object.hasOwn(links, song.ID)) {
      for (const path of links[song.ID]) manual.set(path.toLowerCase(), song);
      continue;
    }
    const id = identity(song);
    if (!id) continue;
    if (!byArtist.has(id.artist)) byArtist.set(id.artist, new Map());
    const titles = byArtist.get(id.artist);
    if (!titles.has(id.title)) titles.set(id.title, song);
  }
  const owner = new Map();
  for (const row of rows) {
    if (!row.Audio) continue;
    let song = manual.get(trackPath(row).toLowerCase());
    if (!song) {
      const id = identity(row),
        titles = id && byArtist.get(id.artist);
      if (!titles) continue;
      song = titles.get(id.title);
      if (!song) {
        const matches = [...titles].filter(([title]) => near(title, id.title));
        if (matches.length !== 1) continue;
        song = matches[0][1];
      }
    }
    if (!groups.has(song)) groups.set(song, []);
    groups.get(song).push(row);
    owner.set(row, song);
  }
  const result = [];
  for (const row of rows) {
    const song = owner.get(row) ?? row;
    const locals = groups.get(song);
    if (!locals) result.push(row);
    else if (locals.length) {
      const first = locals[0];
      result.push({
        ...first,
        InitialKey: locals.find((row) => row.InitialKey)?.InitialKey || "",
        Album: first.Album || song.Album,
        BPM: locals.find((row) => row.BPM)?.BPM || "",
        Artist: first.Artist || song.Artist,
        Title: first.Title || song.Title,
        remoteTrack: song,
        locals,
      });
      groups.set(song, []);
    }
  }
  return result;
}
