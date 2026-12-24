import { tr, message } from "../i18n.js";
import React, { useMemo } from "react";
import { Folder, FileMusic, File } from "lucide-react";
import { count } from "../lib/format.js";

export function SelectionOverview({ lib, checked, inspect }) {
  const visible = useMemo(() => {
    const ids = new Set();
    for (const id of checked) {
      for (let e = lib.rows[id]; e && !ids.has(e.ID); e = lib.rows[e.Parent]) {
        ids.add(e.ID);
      }
    }
    return ids;
  }, [lib, checked]);

  function branch(entry) {
    const selected = checked.has(entry.ID);
    const files = selected ? entry.children.filter((child) => !child.Dir) : [];
    return (
      <details key={entry.ID} open>
        <summary className={selected ? "included" : ""}>
          <Folder />
          {entry.ID === 0 ? lib.Root : entry.Name}
          {selected && (
            <small>
              {count(files.length)} {tr("fájl", files.length)}
            </small>
          )}
        </summary>
        {entry.dirs.filter((dir) => visible.has(dir.ID)).map(branch)}
        {files.length > 0 && (
          <ul>
            {files.map((file) => (
              <li
                key={file.ID}
                onDoubleClick={() => inspect(file)}
                title={
                  message(file.Problem) || tr("Dupla kattintás a részletekhez")
                }
              >
                {file.Audio ? <FileMusic /> : <File />}
                {file.Name}
              </li>
            ))}
          </ul>
        )}
      </details>
    );
  }

  return <div className="tree overview">{branch(lib.rows[0])}</div>;
}
