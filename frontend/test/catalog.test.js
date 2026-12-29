import test from "node:test";
import assert from "node:assert/strict";
import {
  applyLocalDetails,
  catalog,
  cleanName,
  mainFolderSuggestions,
  folderView,
  visibleEntries,
  visibleFolder,
  selectRows,
  selectRange,
  collectTracks,
  searchEntries,
  spotifySearchQuery,
  setAvailability,
} from "../src/lib/catalog.js";

test("a partial batch leaves failed tracks eligible for a later read", () => {
  const rows = [{ ID: 0, Dir: true }, { ID: 1 }, { ID: 2 }, { ID: 3 }];
  applyLocalDetails(rows, [
    { ID: 2, Availability: "Letöltve", Tags: { Artist: "Ella" } },
    { ID: 3, Availability: "Csak a felhőben", Tags: null },
  ]);
  assert.equal(rows[1].checked, undefined);
  assert.equal(rows[2].checked, true);
  assert.equal(rows[2].Artist, "Ella");
  assert.equal(rows[3].Availability, "Csak a felhőben");
});

test("catalog keeps files under their immediate parent", () => {
  const { rows, files, folders, bytes } = catalog({
    Entries: [
      { ID: 0, Dir: true, Parent: -1 },
      { ID: 1, Dir: true, Parent: 0 },
      { ID: 2, Dir: false, Parent: 1, Size: 42 },
    ],
  });
  assert.deepEqual(rows[0].children, [rows[1]]);
  assert.deepEqual(rows[1].children, [rows[2]]);
  assert.deepEqual([files, folders, bytes], [1, 1, 42]);
});

test("resolve the destination in the refreshed catalog", () => {
  const lib = catalog({
    Entries: [
      { ID: 0, Dir: true, Parent: -1 },
      { ID: 1, Dir: true, Parent: 0, Name: "Old" },
      { ID: 2, Dir: true, Parent: 0, Name: "Artist" },
      { ID: 3, Dir: true, Parent: 2, Name: "Album (2026)" },
    ],
  });
  assert.deepEqual(folderView(lib, "Artist\\Album (2026)"), {
    folder: 3,
    expanded: new Set([0, 2, 3]),
  });
  assert.equal(folderView(lib, "").folder, 0);
});

test("additive selection never mixes files and folders and retains the most recent focus", () => {
  const rows = [{ Dir: true }, { Dir: true }, { Dir: true }, { Dir: false }];
  let ids = selectRows(rows, undefined, 1, true);
  assert.deepEqual(ids, [1]);
  ids = selectRows(rows, ids, 2, true);
  assert.deepEqual(ids, [1, 2]);
  assert.deepEqual(selectRows(rows, ids, 1, false), [1]);
  assert.deepEqual(selectRows(rows, ids, 3, true), [3]);
  assert.deepEqual(selectRows(rows, [3], 2, true), [2]);
  ids = selectRows(rows, ids, 2, true);
  assert.deepEqual(ids, [1]);
  assert.deepEqual(selectRows(rows, ids, 1, true), []);
});

test("a range follows the visible order and excludes the other type", () => {
  const visible = [
    { ID: 9, Dir: true },
    { ID: 4, Dir: false },
    { ID: 2, Dir: false },
    { ID: 7, Dir: false },
  ];
  assert.deepEqual(selectRange(visible, 4, 7), [4, 2, 7]);
  assert.deepEqual(selectRange(visible, 7, 4), [7, 2, 4]);
  assert.deepEqual(selectRange(visible, 9, 2), [4, 2]);
  assert.deepEqual(selectRange(visible, 2, 2), [2]);
  assert.deepEqual(selectRange(visible, undefined, 2), [2]);
});

test("files toggle and folders include every nested track", () => {
  const { rows } = catalog({
    Entries: [
      { ID: 0, Dir: true, Parent: -1 },
      { ID: 1, Dir: true, Parent: 0 },
      { ID: 2, Dir: false, Parent: 1, Audio: true },
      { ID: 3, Dir: false, Parent: 1, Audio: false },
      { ID: 4, Dir: false, Parent: 0, Audio: true },
    ],
  });
  assert.deepEqual(selectRows(rows, [2], 4, true), [2, 4]);
  assert.deepEqual(selectRows(rows, [2, 4], 2, true), [4]);
  const ids = (entries) => collectTracks(entries).map((row) => row.ID);
  assert.deepEqual(ids([rows[0]]), [2, 4]);
  assert.deepEqual(ids([rows[4], rows[3]]), [4]);
});

test("folder availability includes nested files and follows downloads", () => {
  const { rows } = catalog({
    Entries: [
      { ID: 0, Dir: true, Parent: -1 },
      { ID: 1, Dir: true, Parent: 0 },
      { ID: 2, Parent: 1, Size: 1, Availability: "Csak a felhőben" },
      { ID: 3, Parent: 0, Size: 1, Availability: "Letöltve" },
      { ID: 4, Dir: true, Parent: 0, Availability: "Letöltve" },
    ],
  });
  assert.equal(rows[1].Availability, "Csak a felhőben");
  assert.equal(rows[0].Availability, "Részben letöltve");
  setAvailability(rows, rows[2], "Letöltve");
  assert.equal(rows[0].Availability, "Letöltve");
  assert.equal(rows[1].Availability, "Letöltve");
  applyLocalDetails(rows, [{ ID: 2, Availability: "Ismeretlen" }]);
  assert.equal(rows[0].Availability, "Ismeretlen");
  assert.equal(rows[4].Availability, "Letöltve");
});

test("search includes matching folders and files, excluding the root and unrelated children", () => {
  const rows = [
    { Name: "Élő gyűjtemény", Dir: true, Parent: -1 },
    { Name: "Élő zene", Dir: true, Parent: 0 },
    { Name: "Other.flac", Parent: 1 },
    { Name: "Album", Dir: true, Parent: 1 },
    { Name: "ÉLŐ.mp3", Parent: 3 },
  ];
  assert.deepEqual(searchEntries(rows, "élŐ"), [rows[1], rows[4]]);
  assert.deepEqual(searchEntries(rows, "lbu"), [rows[3]]);
  assert.deepEqual(searchEntries(rows, ""), []);
});

test("all words match one name or its known tags in any order", () => {
  const song = {
    ID: 0,
    Parent: 1,
    Name: "01. Hedflux - Music Is My Weapon (Far Too Loud Remix).mp3",
  };
  const folder = { Parent: 1, Dir: true, Name: "Hedflux Collection" };
  const rows = [song, folder];
  for (const q of ["hedflux loud", "  LOUD   hedFlux\tremix "])
    assert.deepEqual(searchEntries(rows, q), [song]);
  assert.deepEqual(searchEntries(rows, "collection hed"), [folder]);
  for (const q of ["collection loud", "  ", "hedflux ANJ139D"])
    assert.deepEqual(searchEntries(rows, q), []);
  applyLocalDetails(rows, [
    {
      ID: 0,
      Tags: {
        CatalogNumber: "ANJ139D",
        AlbumArtist: "Guest",
        InitialKey: "A minor",
      },
    },
  ]);
  assert.deepEqual(searchEntries(rows, "guest hedflux anj139d 8a"), [song]);
});

test("Spotify artist and title find tracks outside the playlist", () => {
  const query = spotifySearchQuery({
    Artist: "Hedflux, Far Too Loud",
    Title: "Music Is My Weapon - Remix",
  });
  const local = {
    Parent: 1,
    Name: "01. Hedflux - Music Is My Weapon (Far Too Loud Remix).mp3",
  };
  const tagged = {
    Parent: 2,
    Name: "01.flac",
    Artist: "Hedflux",
    Title: "Music Is My Weapon (Far Too Loud Remix)",
  };
  assert.deepEqual(
    searchEntries([local, tagged, { Parent: 3, Name: "Hedflux.mp3" }], query),
    [local, tagged],
  );
  assert.equal(spotifySearchQuery({ Title: "Éjféli dal" }), "Éjféli dal");
});

test("rename filters forbidden characters from typing and paste", () => {
  assert.equal(cleanName('Élő<>:"/\\|?*\x00\x1f zene.mp3'), "Élő zene.mp3");
  assert.equal(cleanName("A.B - 01 (Ősz) 🎵.flac"), "A.B - 01 (Ősz) 🎵.flac");
});

test("the optimized filter hides only marked folders and preserves the catalog", () => {
  const { rows } = catalog({
    Entries: [
      { ID: 0, Dir: true, Parent: -1 },
      { ID: 1, Dir: true, Parent: 0, Optimized: true },
      { ID: 2, Dir: true, Parent: 0 },
      { ID: 3, Dir: false, Parent: 0, Size: 42 },
    ],
  });
  const root = rows[0];
  assert.deepEqual(visibleEntries(root.children, true), [rows[2], rows[3]]);
  assert.deepEqual(visibleEntries(root.dirs, true), [rows[2]]);
  rows[2].Optimized = true;
  assert.deepEqual(visibleEntries(root.dirs, true), []);
  assert.deepEqual(visibleEntries(root.children, true), [rows[3]]);
  assert.deepEqual(visibleEntries(root.children, false), rows.slice(1));
});

test("hidden ancestors move the folder view to the nearest visible parent", () => {
  const rows = [
    { ID: 0, Parent: -1, Optimized: true },
    { ID: 1, Parent: 0 },
    { ID: 2, Parent: 1 },
    { ID: 3, Parent: 2 },
  ];
  assert.equal(visibleFolder(rows, 3), 3);
  rows[2].Optimized = true;
  assert.equal(visibleFolder(rows, 3), 1);
  rows[1].Optimized = true;
  assert.equal(visibleFolder(rows, 3), 0);
  assert.equal(visibleFolder(rows, 0), 0);
});

test("folder filter combines words, metadata and optimized visibility", () => {
  const folder = { Dir: true, Name: "Blue Moon", Optimized: true };
  const song = { Name: "Moon.mp3", Artist: "Blue Band" };
  const rows = [folder, song, { Name: "Blue.mp3" }];
  assert.deepEqual(visibleEntries(rows, false, "  MOo   blu "), [folder, song]);
  assert.deepEqual(visibleEntries(rows, true, "blue moon"), [song]);
  assert.deepEqual(visibleEntries(rows, false, "moon sun"), []);
  assert.equal(visibleEntries(rows, false, "  "), rows);
});

test("status filter combines with folder filters and respects updated availability", () => {
  const cloud = { Name: "One", Availability: "Csak a felhőben" };
  const local = { Name: "One", Availability: "Letöltve" };
  const optimized = {
    Name: "One",
    Dir: true,
    Optimized: true,
    Availability: "Letöltve",
  };
  const mixed = { Dir: true, Name: "Two", Availability: "Részben letöltve" };
  const rows = [cloud, local, optimized, mixed, { Name: "Three" }];
  assert.equal(visibleEntries(rows, false, "", "all"), rows);
  assert.deepEqual(visibleEntries(rows, false, "", "cloud"), [cloud]);
  assert.deepEqual(visibleEntries(rows, true, "ONE", "local"), [local]);
  assert.deepEqual(visibleEntries(rows, false, "", "local"), [
    local,
    optimized,
  ]);
  cloud.Availability = "Letöltve";
  assert.deepEqual(visibleEntries(rows, false, "", "cloud"), []);
});

test("main folder suggestions ignore case and prefer existing folder spelling", () => {
  const history = ["Singles", "Álbum", "LP"];
  const dirs = [
    { Name: "Singles Live" },
    { Name: "SINGLES" },
    { Name: "Singles link", Problem: "link" },
  ];
  assert.deepEqual(mainFolderSuggestions(history, dirs, ""), history);
  assert.deepEqual(mainFolderSuggestions(history, dirs, "  SingLES "), [
    "SINGLES",
    "Singles Live",
  ]);
  assert.deepEqual(mainFolderSuggestions(history, dirs, "ál"), ["Álbum"]);
  assert.deepEqual(mainFolderSuggestions(null, dirs, "live"), ["Singles Live"]);
});
