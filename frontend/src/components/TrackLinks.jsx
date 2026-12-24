import { tr, message } from "../i18n.js";
import React, { useEffect, useRef, useState } from "react";
import { trackPath } from "../lib/playlists.js";

export function TrackLinks({ entry, rows, save, close }) {
  const dialog = useRef(null);
  const song = entry.remoteTrack ?? entry;
  const [chosen, setChosen] = useState(entry.locals ?? []);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState("");
  useEffect(() => {
    dialog.current.showModal();
  }, []);
  const options = rows.flatMap((row) =>
    row.remoteTrack?.ID === song.ID
      ? row.locals
      : row.Audio && !row.remoteTrack
        ? [row]
        : [],
  );
  async function submit() {
    setPending(true);
    try {
      await save(song, chosen);
      close();
    } catch (e) {
      setError(message(String(e)));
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
      <h2>{tr("Összekapcsolás")}</h2>
      <p>
        {song.Artist} – {song.Title}
      </p>
      <fieldset disabled={pending}>
        <input
          type="search"
          placeholder={tr("Keresés a lista helyi zenéi között…")}
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
        />
        <div className="track-options">
          {options.length === 0 && (
            <p>{tr("Nincs szabad helyi szám ezen a listán.")}</p>
          )}
          {options
            .filter((row) =>
              [row.Artist, row.Title, trackPath(row)]
                .join(" ")
                .toLowerCase()
                .includes(filter.toLowerCase()),
            )
            .map((row) => (
              <label key={row.ID}>
                <input
                  type="checkbox"
                  checked={chosen.includes(row)}
                  onChange={(e) =>
                    setChosen(
                      e.target.checked
                        ? [...chosen, row]
                        : chosen.filter((r) => r !== row),
                    )
                  }
                />
                <span className="truncate" title={trackPath(row)}>
                  {[row.Artist, row.Title].filter(Boolean).join(" – ") ||
                    row.Name}
                  <br />
                  <small>{trackPath(row)}</small>
                </span>
              </label>
            ))}
        </div>
      </fieldset>
      {error && <p role="alert">{error}</p>}
      <div className="flex justify-end gap-3">
        <button disabled={pending} onClick={close}>
          {tr("Mégse")}
        </button>
        <button
          className="primary"
          disabled={pending || !chosen.length}
          onClick={submit}
        >
          {tr("Összekapcsolás (")}
          {chosen.length})
        </button>
      </div>
    </dialog>
  );
}
