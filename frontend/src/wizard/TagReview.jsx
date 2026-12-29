import { tr, message } from "../i18n.js";
import { AudioAnalysis } from "../components/AudioAnalysis.jsx";
import { canAnalyze, missingFields } from "../lib/localAnalysis.js";
import { camelot } from "../lib/camelot.js";
import { FolderOpen, Undo2 } from "lucide-react";
import { hasChanges, reviewGroups } from "../lib/tagReview.js";
import React, { useMemo, useRef, useState } from "react";
import { count, size } from "../lib/format.js";
import "./tagReview.css";

const tagColumns = () => [
  ["TrackNumber", tr("Sorszám")],
  ["AlbumArtist", tr("Albumelőadó")],
  ["CatalogNumber", tr("Katalógus")],
  ["Album", "Album"],
  ["Year", tr("Év")],
  ["Artist", tr("Előadó")],
  ["Title", tr("Cím")],
  ["InitialKey", tr("Kulcs")],
  ["BPM", "BPM"],
  ["Length", tr("Hossz")],
];

export function TagReview({ rows, lib, onEdit, onReset, onOpenFolder, pending }) {
  const columns = tagColumns();
  const [jobs, setJobs] = useState(null);
  const [edit, setEdit] = useState(null);
  const input = useRef(null);
  const committing = useRef(false);
  const [undoError, setUndoError] = useState("");

  async function commit() {
    if (!edit || committing.current || pending) return false;
    if (edit.value === edit.initial) {
      setEdit(null);
      return true;
    }
    committing.current = true;
    try {
      await onEdit(edit.id, edit.key, edit.value);
      setEdit(null);
      return true;
    } catch (error) {
      setEdit({ ...edit, error: message(String(error)) });
      input.current?.focus();
      return false;
    } finally {
      committing.current = false;
    }
  }

  async function undo(row, key) {
    setUndoError("");
    if (edit && (edit.id !== row.ID || edit.key !== key)) {
      if (!(await commit())) return;
    }
    setEdit(null);
    try {
      await onEdit(row.ID, key, String(row.Tags[key] || ""));
    } catch (error) {
      setUndoError(message(String(error)));
    }
  }

  function handleKey(event) {
    event.stopPropagation();
    if (pending || event.nativeEvent.isComposing) return;
    if (event.key === "Escape") {
      event.preventDefault();
      setEdit(null);
    } else if (event.key === "Enter") {
      event.preventDefault();
      commit();
    }
  }
  const [filter, setFilter] = useState("all");
  const lists = useMemo(() => reviewGroups(rows), [rows]);
  const writable = lists.update;
  const visible = lists[filter];
  const candidates = useMemo(() => visible.flatMap((row) => {
    const entry = lib.rows[row.ID];
    if (row.Warning || !canAnalyze(entry)) return [];
    const fields = missingFields(row);
    return fields.length ? [{ entry, fields }] : [];
  }), [visible, lib]);
  const groups = new Map();
  for (const row of visible) {
    const parent = lib.rows[row.ID].Parent;
    if (!groups.has(parent)) groups.set(parent, []);
    groups.get(parent).push(row);
  }
  const total = writable.reduce(
    (sum, row) => sum + Object.keys(row.Suggestions).length,
    0,
  );
  return (
    <>
      {total ? (
        <p>
          {tr("A Módosítás és tovább gomb")} {count(writable.length)}{" "}
          {tr("fájlba menti a kiemelt változtatásokat (", writable.length)}
          {count(total)}{" "}
          {tr(
            "mező). Az írás helyben történik, biztonsági másolat nélkül.",
            total,
          )}
        </p>
      ) : (
        <p>
          {tr(
            "Nincs módosítandó címke. A Tovább gombbal megnyithatod a mappák újrarendezését.",
          )}
        </p>
      )}
      <p>
        {tr(
          "Dupla kattintással szerkesztheted a címkét. Az Enter vagy a kikattintás frissíti az előnézetet, az Esc elveti a bevitelt.",
        )}
      </p>
      {undoError && <p role="alert">{undoError}</p>}
      <div className="review-filters" role="group" aria-label={tr("Fájlok szűrése")}>
        {[
          ["all", tr("Összes")],
          ["update", tr("Módosítandó")],
          ["unchanged", tr("Változatlan")],
          ["skipped", tr("Kihagyott")],
        ].map(([key, label]) => (
          <button
            key={key}
            type="button"
            aria-pressed={filter === key}
            disabled={pending}
            onMouseDown={(event) => event.preventDefault()}
            onClick={async () => {
              if (edit && !(await commit())) return;
              setFilter(key);
            }}
          >
            {label}
            <strong>{count(lists[key].length)}</strong>
          </button>
        ))}
        <button
          type="button"
          className="ml-auto"
          disabled={pending || !!edit || !candidates.length}
          onClick={() => setJobs(candidates)}
        >
          {tr("Hiányzó BPM és hangnem elemzése")} ({count(candidates.length)})
        </button>
      </div>
      {jobs && <AudioAnalysis jobs={jobs} apply={onEdit} close={() => setJobs(null)} />}
      <div className="tag-review" key={filter}>
        <table>
          <thead>
            <tr>
              <th scope="col">{tr("Mappa")}</th>
              {columns.map(([key, label]) => (
                <th key={key} scope="col">
                  {visible.some((row) => !row.Warning && row.Suggestions?.[key]) && (
                    <button
                      className="undo-tag"
                      type="button"
                      disabled={pending}
                      title={
                        label + (" " + tr("– az egész oszlop visszaállítása"))
                      }
                      aria-label={label + (" " + tr("oszlop visszaállítása"))}
                      onMouseDown={(event) => event.preventDefault()}
                      onClick={async () => {
                        if (edit && edit.key !== key && !(await commit()))
                          return;
                        setEdit(null);
                        setUndoError("");
                        onReset(key);
                      }}
                    >
                      <Undo2 aria-hidden="true" />
                    </button>
                  )}
                  {label}
                </th>
              ))}
              <th scope="col">{tr("Egyebek")}</th>
            </tr>
          </thead>
          {Array.from(groups, ([parent, tracks]) => (
            <tbody key={parent}>
              {tracks.map((row) => {
                const entry = lib.rows[row.ID];
                return (
                  <tr key={entry.ID}>
                    <th scope="row">
                      <div className="review-folder">
                        <span className="truncate" title={entry.Folder}>
                          {lib.rows[parent].Name}
                        </span>
                        <button
                          type="button"
                          title={tr("Tartalmazó mappa megnyitása az Intézőben")}
                          aria-label={tr("Tartalmazó mappa megnyitása az Intézőben") + " – " + entry.Name}
                          disabled={pending}
                          onMouseDown={(event) => event.preventDefault()}
                          onClick={() => onOpenFolder(entry.ID)}
                        >
                          <FolderOpen aria-hidden="true" />
                        </button>
                      </div>
                      <small title={entry.Name}>{entry.Name}</small>
                      {row.NameFallback && (
                        <small className="review-warning">
                          {hasChanges(row)
                            ? tr("Javaslat név alapján. A címkék mentése sikertelen lehet.")
                            : tr("A címkék nem olvashatók.")}
                        </small>
                      )}
                      {row.Warning && (
                        <small className="review-warning">
                          {message(row.Warning)}
                        </small>
                      )}
                    </th>
                    {columns.map(([key, label]) => {
                      const value = row.Tags[key];
                      const suggestion = !row.Warning && row.Suggestions?.[key];
                      const initial = suggestion?.Value ?? String(value || "");
                      const displayed =
                        key === "InitialKey" ? camelot(initial) : initial;
                      const editable =
                        !row.Warning && key !== "Length" && !pending;
                      const editing = edit?.id === row.ID && edit.key === key;
                      return (
                        <td
                          key={key}
                          title={displayed !== initial ? initial : undefined}
                          className={editable ? "editable" : ""}
                          onDoubleClick={
                            editable && !editing
                              ? () =>
                                  setEdit({
                                    id: row.ID,
                                    key,
                                    initial,
                                    value: initial,
                                  })
                              : undefined
                          }
                        >
                          {suggestion && (
                            <button
                              type="button"
                              className="undo-tag"
                              disabled={pending}
                              title={
                                tr("Eredeti érték visszaállítása:") +
                                " " +
                                (value || tr("üres"))
                              }
                              aria-label={
                                label +
                                (" " + tr("visszaállítása –") + " ") +
                                entry.Name
                              }
                              onMouseDown={(event) => event.preventDefault()}
                              onClick={() => undo(row, key)}
                              onDoubleClick={(event) => event.stopPropagation()}
                            >
                              <Undo2 aria-hidden="true" />
                            </button>
                          )}
                          {editing ? (
                            <>
                              <input
                                ref={input}
                                autoFocus
                                aria-label={label + " – " + entry.Name}
                                aria-invalid={!!edit.error}
                                readOnly={pending}
                                value={edit.value}
                                onFocus={(event) => event.target.select()}
                                onChange={(event) =>
                                  setEdit({
                                    ...edit,
                                    value: event.target.value,
                                    error: "",
                                  })
                                }
                                onKeyDown={handleKey}
                                onBlur={commit}
                              />
                              {edit.error && (
                                <small role="alert">{edit.error}</small>
                              )}
                            </>
                          ) : suggestion ? (
                            <>
                              <strong>{displayed}</strong>
                              <small>{message(suggestion.Source)}</small>
                              {!!value && (
                                <small>
                                  {tr("Eredeti:")} {value}
                                </small>
                              )}
                            </>
                          ) : (
                            displayed || "—"
                          )}
                        </td>
                      );
                    })}
                    <td>
                      {entry.Ext?.toUpperCase()}
                      <small>{size(entry.Size)}</small>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          ))}
        </table>
        {!visible.length && (
          <p>
            {rows.length
              ? tr("Ebben a kategóriában nincs fájl.")
              : tr("A kijelölt mappákban nincs fájl.")}
          </p>
        )}
      </div>
    </>
  );
}
