import { tr } from "../i18n.js";
import { FolderFlag } from "./FolderFlag.jsx";
import React from "react";
import { FolderOpen, Folder, ChevronRight, ChevronDown } from "lucide-react";
import { visibleEntries } from "../lib/catalog.js";
import { cx } from "../lib/format.js";

export function Tree({
  entry,
  expanded,
  toggle,
  go,
  current,
  checked,
  onCheck,
  folderMenu,
  toggleOptimized,
  hideOptimized = false,
  depth = 0,
}) {
  const dirs = visibleEntries(entry.dirs, hideOptimized);
  const active = checked ? checked.has(entry.ID) : entry.ID === current;
  const show = expanded.has(entry.ID);
  const Arrow = show ? ChevronDown : ChevronRight;
  const Icon = active ? FolderOpen : Folder;
  return (
    <>
      <div
        style={{ paddingLeft: 8 + depth * 15 }}
        onContextMenu={
          folderMenu ? (event) => folderMenu(event, entry) : undefined
        }
        className={cx("branch", active && "active")}
      >
        <button
          disabled={!dirs.length}
          onClick={() => toggle(entry.ID)}
          aria-label={show ? tr("Összecsukás") : tr("Kibontás")}
        >
          {!!dirs.length && <Arrow />}
        </button>
        {checked ? (
          <label title={entry.Name}>
            <input
              type="checkbox"
              checked={active}
              onChange={() => onCheck(entry.ID)}
            />
            <Icon />
            <span>{entry.Name}</span>
          </label>
        ) : (
          <button onClick={() => go(entry.ID)} title={entry.Name}>
            <Icon />
            <span>{entry.Name}</span>
          </button>
        )}
        {toggleOptimized && (
          <FolderFlag entry={entry} toggleOptimized={toggleOptimized} />
        )}
      </div>
      {show &&
        dirs.map((e) => (
          <Tree
            key={e.ID}
            entry={e}
            {...{
              hideOptimized,
              expanded,
              toggle,
              go,
              current,
              checked,
              onCheck,
              folderMenu,
              toggleOptimized,
            }}
            depth={depth + 1}
          />
        ))}
    </>
  );
}
