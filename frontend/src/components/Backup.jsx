import React, { useEffect, useRef, useState } from "react";
import { Archive, LoaderCircle } from "lucide-react";
import { locale, message, tr } from "../i18n.js";
import { count, size } from "../lib/format.js";

export function Backup({ library, disabled }) {
  const dialog = useRef(null);
  const [last, setLast] = useState(null);
  const [estimate, setEstimate] = useState(null);
  const [error, setError] = useState("");
  const [phase, setPhase] = useState("");
  const [progress, setProgress] = useState(null);
  const api = window.go.main.Desktop;
  useEffect(() => {
    let active = true;
    api.LastBackup()
      .then((result) => { if (active) setLast(result); })
      .catch(() => { if (active) setLast({ unavailable: true }); });
    return () => { active = false; };
  }, [library]);

  async function preview() {
    setEstimate(null);
    setError("");
    setPhase("scan");
    dialog.current.showModal();
    try {
      setEstimate(await api.BackupSize());
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setPhase("");
    }
  }

  async function create() {
    setError("");
    setProgress(null);
    setPhase("save");
    const unsubscribe = window.runtime.EventsOn("backup:progress", (done, total) =>
      setProgress({ done, total }),
    );
    try {
      const result = await api.CreateBackup(library.Root);
      if (result.Path) {
        setLast(result);
        setPhase("done");
      } else setPhase("");
    } catch (e) {
      setError(String(e) === "context canceled" ? tr("A mentés megszakítva.") : message(String(e)));
      setPhase("");
    } finally {
      unsubscribe();
    }
  }

  const when = !last ? "…" : last.unavailable ? tr("Ismeretlen")
    : last.Completed ? new Date(last.Completed).toLocaleString(locale, {
        dateStyle: "short", timeStyle: "short",
      }) : tr("Még nincs mentés");
  const pending = phase === "scan" || phase === "save";
  return (
    <>
      <button
        disabled={disabled || pending}
        title={last?.Path || tr("Biztonsági mentés")}
        onClick={preview}
      >
        <Archive />
        <span className="text-left leading-tight">
          {tr("Biztonsági mentés")}
          <small className="block">{when}</small>
        </span>
      </button>
      <dialog ref={dialog} className="settings-page" onCancel={(e) => {
        if (pending) e.preventDefault();
      }}>
        <h2>{tr("Biztonsági mentés")}</h2>
        {phase === "done" ? (
          <>
            <p>{tr("A biztonsági mentés elkészült.")}</p>
            <p className="break-all select-text">{last.Path}</p>
            {last.Warning && <p role="alert">{tr("A mentés idejét nem sikerült rögzíteni.")} {message(last.Warning)}</p>}
          </>
        ) : (
          <>
            <p className="break-all">{library.Root}</p>
            {phase === "scan" && <p>{tr("A gyűjtemény méretének kiszámítása…")}</p>}
            {estimate && (
              <>
                <fieldset>
                  <legend>{tr("Teljes gyűjtemény")} · {count(estimate.Files)} {tr("fájl", estimate.Files)}</legend>
                  <p>{tr("Tömörítés előtt")} · {size(estimate.Bytes)}</p>
                  <p>{tr("Becsült ZIP-méret")} · <strong>{size(estimate.Estimate)}</strong></p>
                  {estimate.CloudFiles > 0 && (
                    <p>{tr("Mentés előtt letöltendő")} · {count(estimate.CloudFiles)} {tr("fájl", estimate.CloudFiles)} · {size(estimate.CloudBytes)}</p>
                  )}
                </fieldset>
                <p>{tr("A tényleges méret a tömöríthetőségtől függ. Válassz a gyűjteményen kívüli célmappát.")}</p>
              </>
            )}
            {phase === "save" && (
              <div className="flex items-center gap-2 mt-4">
                <LoaderCircle className="animate-spin" />
                {tr("Mentés folyamatban…")}
                {progress && <span>{count(progress.done)} / {count(progress.total)}</span>}
              </div>
            )}
          </>
        )}
        {error && <p role="alert">{error}</p>}
        <div className="flex justify-end gap-3 mt-4">
          {phase === "save" ? (
            <button onClick={() => api.CancelBackup()}>{tr("Mégse")}</button>
          ) : (
            <button disabled={pending} onClick={() => dialog.current.close()}>{tr("Bezárás")}</button>
          )}
          {estimate && !phase && (
            <button className="primary" onClick={create}>{tr("Mentés helyének kiválasztása…")}</button>
          )}
        </div>
      </dialog>
    </>
  );
}
