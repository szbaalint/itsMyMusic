import test from "node:test";
import assert from "node:assert/strict";
import {
  sortedLists,
  sortPlaylist,
  trackPath,
  mixedKeys,
  reorderMixed,
  playlistContent,
  filterPlaylist,
  dropPosition,
} from "../src/lib/playlists.js";

test("sort by newest change or Hungarian names without changing storage order", () => {
  const a = { Name: "Album 2", Modified: 1 };
  const b = { Name: "Album 10", Modified: 3 };
  const c = { Name: "Zene", Modified: 2 };
  const lists = [c, b, a];
  assert.deepEqual(sortedLists(lists, "abc"), [a, b, c]);
  assert.deepEqual(sortedLists(lists, "modified"), [b, c, a]);
  assert.deepEqual(lists, [c, b, a]);
});

test("paths disambiguate equal names and keep unavailable references", () => {
  const a = { Name: "Track.flac", Folder: "D:\\A", Audio: true };
  const b = { ...a, Folder: "D:\\B" };
  const list = { Tracks: ["d:\\b\\Track.flac", "E:\\Music\\Missing.mp3"] };
  assert.deepEqual(playlistContent(list, [a, b]), {
    available: [b],
    missing: [list.Tracks[1]],
  });
});

test("playlist insertion uses visible neighbours and ignores unchanged positions", () => {
  const rows = ["a", "b", "c"];
  assert.deepEqual(dropPosition(rows, 2, 0), { action: "before", target: "a" });
  assert.deepEqual(dropPosition(rows, 0, 3), { action: "after", target: "c" });
  assert.deepEqual(dropPosition(rows, 0, 2), { action: "before", target: "c" });
  assert.equal(dropPosition(rows, 1, 1), null);
  assert.equal(dropPosition(rows, 1, 2), null);
});

test("Spotify items move between local tracks and retain their positions offline", () => {
  const local = [
    { ID: 1, Audio: true, Name: "a.mp3", Folder: "C:\\Music" },
    { ID: 2, Audio: true, Name: "b.mp3", Folder: "C:\\Music" },
  ];
  const remote = [
    { ID: "spotify:a:1", Title: "Track" },
    { ID: "spotify:a:2", Title: "Track" },
  ];
  const list = { Tracks: local.map(trackPath) };
  const all = playlistContent(list, local, remote).available;
  assert.equal(all.length, 4);
  assert.equal(all[2].Folder, "");
  assert.equal(all[2].Spotify, true);
  list.Order = reorderMixed(list, remote, all[3], all[1], "before");
  assert.deepEqual(
    playlistContent(list, local, remote).available.map((e) => e.ID),
    [1, "spotify:a:2", 2, "spotify:a:1"],
  );
  assert.deepEqual(playlistContent(list, local).available, local);
  assert.deepEqual(mixedKeys(list, null), list.Order);
  assert.deepEqual(
    playlistContent(list, local, [remote[0]]).available.map((e) => e.ID),
    [1, 2, "spotify:a:1"],
  );
  assert.deepEqual(reorderMixed(list, remote, all[0], all[2], "after"), [
    "spotify:a:2",
    list.Tracks[1],
    "spotify:a:1",
    list.Tracks[0],
  ]);
});

import { pairedRows } from "../src/lib/pairing.js";

test("group local versions with Spotify and move them together", () => {
  const a = {
    Audio: true,
    ID: 1,
    Name: "01. Hedflux - Music Is My Weapon.flac",
    Folder: "D:\\Mix",
  };
  const b = {
    ...a,
    ID: 2,
    Name: "x.mp3",
    Artist: "HÉDFLUX",
    Title: "Music is my wepon!",
  };
  const c = {
    ...b,
    ID: 3,
    Name: "y.mp3",
    Title: "Music Is My Weapon (Far Too Loud Remix)",
  };
  const song = {
    ID: "spotify:a:1",
    Spotify: true,
    Artist: "Hedflux",
    Title: "Music Is My Weapon (Original Mix)",
  };
  const rows = [a, b, c, song];
  const grouped = pairedRows(rows);
  assert.equal(grouped.length, 2);
  assert.deepEqual(grouped[0].locals, [a, b]);
  assert.equal(grouped[1], c);
  const list = { Tracks: [a, b, c].map(trackPath) };
  list.Order = reorderMixed(list, [song], grouped[0], c, "after");
  assert.deepEqual(list.Order, [
    trackPath(c),
    trackPath(a),
    trackPath(b),
    song.ID,
  ]);
  assert.deepEqual(pairedRows(rows, { [song.ID]: [] }), rows);
  assert.deepEqual(pairedRows(rows, { [song.ID]: [trackPath(c)] })[2].locals, [
    c,
  ]);
  assert.equal(pairedRows([...rows, { ...song, ID: "spotify:a:2" }]).length, 3);
  assert.deepEqual(pairedRows([a, b, c]), [a, b, c]);
});

test("playlist filter uses only artist, title and album and keeps order", () => {
  const a = {
    Artist: "The Artist",
    Title: "Blue Sky",
    Album: "Night",
    Name: "hidden.mp3",
  };
  const b = { Artist: "Blue", Title: "Night", Album: "Sky", Spotify: true };
  const rows = [a, b, { Title: "Blue Sky" }];
  assert.equal(filterPlaylist(rows, "  "), rows);
  assert.deepEqual(filterPlaylist(rows, "  SKY niG blu "), [a, b]);
  assert.deepEqual(filterPlaylist(rows, "art sky"), [a]);
  assert.deepEqual(filterPlaylist(rows, "hidden"), []);
  assert.equal(rows.length, 3);
});

test("automatic sorting respects paired positions and leaves source rows intact", () => {
  const song = { ID: "spotify:a", Name: "Z", Spotify: true };
  const paired = { Name: "B", remoteTrack: { ID: "spotify:b" } };
  const local = { Name: "A" };
  const rows = [paired, local, song];
  const remote = [song, paired.remoteTrack];
  assert.deepEqual(sortPlaylist(rows), [local, paired, song]);
  assert.deepEqual(sortPlaylist(rows, "spotify", remote), [song, paired, local]);
  assert.deepEqual(sortPlaylist(rows, "manual"), [paired, local, song]);
});
