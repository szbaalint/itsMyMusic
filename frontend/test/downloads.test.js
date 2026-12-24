import test from "node:test";
import assert from "node:assert/strict";
import { processTracks } from "../src/lib/downloads.js";

for (const limit of [1, 3, 32]) {
  test("parallel downloads with limit " + limit, async () => {
    const tracks = [1, 2, 3, 4, 5];
    let active = 0, peak = 0;
    const visited = [];
    await processTracks(tracks, limit, () => false, async (id) => {
      visited.push(id);
      peak = Math.max(peak, ++active);
      await Promise.resolve();
      active--;
    });
    assert.equal(peak, Math.min(limit, tracks.length));
    assert.deepEqual(visited, tracks);
  });
}
test("stop waits for current downloads without starting another", async () => {
  let stopped = false;
  const done = [];
  await processTracks([1, 2, 3], 2, () => stopped, async (id) => {
    await Promise.resolve();
    stopped = true;
    done.push(id);
  });
  assert.deepEqual(done, [1, 2]);
});
