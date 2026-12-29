import test from "node:test";
import assert from "node:assert/strict";
import { exportGroups, exportTracks } from "../src/lib/export.js";

test("export keeps playlist order, selects variants and excludes Spotify-only rows", () => {
  const local = { ID: 1, Folder: "A", Name: "song.mp3" };
  const other = { ...local, ID: 2, Folder: "B" };
  const alt = { ...local, ID: 3, Name: "song.wav" };
  const { groups, skipped } = exportGroups([
    other, { Spotify: true }, local, alt,
    { locals: [{ ID: 4 }, { ID: 5 }] },
  ]);
  assert.equal(skipped, 1);
  assert.deepEqual(exportTracks(groups, { 1: 1, 4: 1 }).map((r) => r.ID), [2, 3, 5]);
});
