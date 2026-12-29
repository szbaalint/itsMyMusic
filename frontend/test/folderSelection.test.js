import test from "node:test";
import assert from "node:assert/strict";
import { initialSelection, toggleFolder } from "../src/lib/folderSelection.js";

test("unchecking clears nested folders and rechecking selects only the parent", () => {
  const child = { ID: 1, dirs: [{ ID: 2, dirs: [] }] };
  const root = { ID: 0, dirs: [child, { ID: 3, dirs: [] }] };
  const all = initialSelection([root], [0]);
  assert.deepEqual(all, new Set([0, 1, 2, 3]));
  assert.deepEqual(toggleFolder(all, child), new Set([0, 3]));
  const empty = toggleFolder(all, root);
  assert.equal(empty.size, 0);
  assert.deepEqual(toggleFolder(empty, root), new Set([0]));
  assert.equal(all.size, 4);
});

test("Optimize includes descendants of every selected folder once", () => {
  const nested = { ID: 2, dirs: [] };
  const first = { ID: 1, dirs: [nested] };
  const second = { ID: 3, dirs: [{ ID: 4, dirs: [] }] };
  const rows = [null, first, nested, second];
  assert.deepEqual(initialSelection(rows, [1, 2, 3]), new Set([1, 2, 3, 4]));
});
