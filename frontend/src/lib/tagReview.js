export const hasChanges = (row) =>
  !row.Warning && Object.keys(row.Suggestions || {}).length > 0;

export function reviewGroups(rows) {
  const groups = { all: rows, update: [], unchanged: [], skipped: [] };
  for (const row of rows) {
    if (hasChanges(row)) groups.update.push(row);
    else if (row.Warning || row.NameFallback) groups.skipped.push(row);
    else groups.unchanged.push(row);
  }
  return groups;
}
