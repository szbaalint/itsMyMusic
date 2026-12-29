function* folderBranch(root) {
  const pending = [root];
  while (pending.length) {
    const folder = pending.pop();
    yield folder.ID;
    for (const child of folder.dirs) pending.push(child);
  }
}

export function toggleFolder(checked, folder) {
  const next = new Set(checked);
  if (checked.has(folder.ID)) {
    for (const id of folderBranch(folder)) next.delete(id);
  } else {
    next.add(folder.ID);
  }
  return next;
}

export function initialSelection(rows, folders) {
  const checked = new Set();
  for (const id of folders) {
    if (checked.has(id)) continue;
    for (const child of folderBranch(rows[id])) checked.add(child);
  }
  return checked;
}
