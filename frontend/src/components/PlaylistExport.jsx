import React, { useEffect, useRef, useState } from "react";
import { message, tr } from "../i18n.js";
import { exportGroups, exportTracks } from "../lib/export.js";
import { trackPath } from "../lib/playlists.js";

export function PlaylistExport({ snapshot, save, close }) {
  const dialog = useRef(null);
  const [format, setFormat] = useState("m3u");
  const [copy, setCopy] = useState(false);
  const [choices, setChoices] = useState({});
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [{ groups, skipped }] = useState(() => exportGroups(snapshot.rows));
  const multiple = groups.filter((group) => group.length > 1);
  const extensions = [...new Set(multiple.flat().map((r) => r.Ext.toUpperCase()))];
  useEffect(() => {
    dialog.current.showModal();
  }, []);

  function prefer(ext) {
    const next = {};
    for (const group of multiple) {
      const i = group.findIndex((r) => r.Ext.toUpperCase() === ext);
      if (i >= 0) next[group[0].ID] = i;
    }
    setChoices(next);
  }

  async function submit() {
    setPending(true);
    setError("");
    try {
      const path = await save(snapshot.id, format, copy, exportTracks(groups, choices));
      if (path) close(path);
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setPending(false);
    }
  }

  return (
    <dialog
      ref={dialog}
      className="settings-page"
      onCancel={(e) => {
        e.preventDefault();
        if (!pending) close();
      }}
    >
      <h2>{tr("Lejátszási lista exportálása")}</h2>
      <p className="truncate">{snapshot.name} · {groups.length} {tr("szám", groups.length)}</p>
      {skipped > 0 && <p role="alert">{tr("Csak Spotify-on elérhető, kimarad:")} {skipped}</p>}
      {snapshot.offline && <p role="alert">{tr("A Spotify-lista nem érhető el. Csak a helyi számok exportálhatók.")}</p>}
      {snapshot.missing > 0 && <p role="alert">{tr("Hiányzó helyi fájlok, kimaradnak:")} {snapshot.missing}</p>}
      <fieldset disabled={pending || !groups.length}>
        <legend>{tr("Formátum")}</legend>
        <select aria-label={tr("Formátum")} value={format} onChange={(e) => setFormat(e.target.value)}>
          <option value="m3u">M3U</option>
          <option value="nml">NML · Native Instruments Traktor</option>
        </select>
        <label className="mt-3">
          <input type="checkbox" checked={copy} onChange={(e) => setCopy(e.target.checked)} />
          {tr("Zenefájlok másolása a lista mellé")}
        </label>
        {!copy && <p>{tr("A lista az eredeti fájlokra fog hivatkozni.")}</p>}
      </fieldset>
      {multiple.length > 0 && (
        <fieldset disabled={pending}>
          <legend>{tr("Fájlváltozatok")}</legend>
          <div className="flex flex-wrap gap-2">
            {extensions.map((ext) => (
              <button key={ext} onClick={() => prefer(ext)}>{ext} {tr("ahol elérhető")}</button>
            ))}
          </div>
          <div className="mt-3 max-h-48 overflow-auto">
            {multiple.map((group) => {
              const id = group[0].ID;
              return (
                <select
                  key={id}
                  aria-label={group[0].Name}
                  value={choices[id] ?? 0}
                  onChange={(e) => setChoices({ ...choices, [id]: Number(e.target.value) })}
                >
                  {group.map((row, i) => (
                    <option key={row.ID} value={i}>{row.Ext.toUpperCase()} · {trackPath(row)}</option>
                  ))}
                </select>
              );
            })}
          </div>
        </fieldset>
      )}
      {error && <p role="alert">{error}</p>}
      <div className="flex justify-end gap-3 mt-4">
        <button disabled={pending} onClick={() => close()}>{tr("Mégse")}</button>
        <button className="primary" disabled={pending || !groups.length} onClick={submit}>
          {pending ? tr("Exportálás…") : tr("Exportmappa kiválasztása")}
        </button>
      </div>
    </dialog>
  );
}
