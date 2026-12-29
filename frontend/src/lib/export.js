// Keep the first position of a track. Spotify pairings take precedence over
// same-folder files that differ only by their audio extension.
export function exportGroups(rows) {
  const groups = [], byStem = new Map();
  let skipped = 0;
  for (const row of rows) {
    if (row.Spotify) {
      skipped++;
    } else if (row.locals) {
      groups.push(row.locals);
    } else {
      const stem = (row.Folder + "/" + row.Name.replace(/\.[^.]+$/, "")).toLowerCase();
      if (!byStem.has(stem)) {
        const group = [];
        groups.push(group);
        byStem.set(stem, group);
      }
      byStem.get(stem).push(row);
    }
  }
  return { groups, skipped };
}

export function exportTracks(groups, choices) {
  return groups.map((group) => {
    const { ID, Artist = "", Title = "" } = group[choices[group[0].ID] ?? 0];
    return { ID, Artist, Title };
  });
}
