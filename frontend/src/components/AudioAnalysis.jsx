import React, { useEffect, useRef, useState } from "react";
import { tr, message } from "../i18n.js";
import { camelot } from "../lib/camelot.js";
import { trackPath } from "../lib/playlists.js";
import { estimate } from "../lib/localAnalysis.js";
import { LoaderCircle } from "lucide-react";

const desktop = () => window.go.main.Desktop;
const display = (field, value) =>
  field === "InitialKey" ? camelot(value) : value;

export function AudioAnalysis({ jobs, apply, close }) {
  const dialog = useRef(null);
  const [progress, setProgress] = useState(0);
  const [result, setResult] = useState(null);
  const [checked, setChecked] = useState({});
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);
  const [failures, setFailures] = useState([]);
  const batch = !!apply;
  useEffect(() => {
    dialog.current.showModal();
    const controller = new AbortController();
    const { signal } = controller;
    let source;
    async function release() {
      if (!source) return;
      const url = source.URL;
      source = null;
      await desktop().EndAnalysis(url);
    }
    async function run() {
      let updated = 0;
      const failed = [];
      for (const [i, job] of jobs.entries()) {
        if (signal.aborted) return;
        setProgress(i);
        try {
          source = await desktop().BeginAnalysis(
            job.entry.ID,
            trackPath(job.entry),
          );
          if (signal.aborted) return;
          const values = await estimate(source, signal);
          if (signal.aborted) return;
          if (!batch) {
            setChecked({ BPM: !source.BPM, InitialKey: !source.InitialKey });
            setResult({ source, values });
            return;
          }
          let changed = false;
          for (const key of job.fields) {
            if (signal.aborted) return;
            if (!values[key]) continue;
            await apply(job.entry.ID, key, values[key]);
            changed = true;
          }
          if (changed) updated++;
        } catch (e) {
          if (signal.aborted) return;
          if (!batch) throw e;
          failed.push(job.entry.Name + " · " + message(String(e)));
        } finally {
          if (batch || signal.aborted) await release();
        }
      }
      setFailures(failed);
      setResult({ updated });
    }
    run().catch((e) => {
      if (!signal.aborted) setError(message(String(e)));
    });
    return () => {
      controller.abort();
      release().catch(() => {});
    };
  }, []);
  const selected = {};
  if (result && !batch) {
    for (const [key, value] of Object.entries(result.values)) {
      if (
        value &&
        checked[key] &&
        display(key, value) !== display(key, result.source[key])
      )
        selected[key] = value;
    }
  }
  async function save() {
    setPending(true);
    try {
      await desktop().SaveAnalysis(
        result.source.URL,
        selected.BPM || "",
        selected.InitialKey || "",
      );
      close(selected);
    } catch (e) {
      setError(message(String(e)));
      setResult(null);
      setPending(false);
    }
  }
  return (
    <dialog
      className="settings-page"
      ref={dialog}
      onCancel={(e) => {
        e.preventDefault();
        if (!pending) close();
      }}
    >
      <h2>{tr("BPM és hangnem elemzése")}</h2>
      {!result && !error && (
        <div role="status" className="flex items-center gap-2 mt-4">
          <LoaderCircle className="animate-spin" /> {progress + 1} /{" "}
          {jobs.length}
        </div>
      )}
      {(!batch || !result) && (
        <p className="break-all">{jobs[progress].entry.Name}</p>
      )}
      {result && !batch && (
        <>
          <fieldset disabled={pending}>
            <legend>{tr("Jelenlegi érték → becslés")}</legend>
            {["BPM", "InitialKey"].map((key) => {
              const old = display(key, result.source[key]),
                value = display(key, result.values[key]);
              return (
                <label key={key}>
                  <input
                    type="checkbox"
                    disabled={!value || value === old}
                    checked={!!value && value !== old && !!checked[key]}
                    onChange={(e) =>
                      setChecked({ ...checked, [key]: e.target.checked })
                    }
                  />
                  <strong className="w-24">
                    {key === "BPM" ? "BPM" : tr("Hangnem")}
                  </strong>
                  {old || "—"} → {value || tr("Bizonytalan")}
                  {key === "InitialKey" &&
                    value &&
                    " (" + result.values[key] + ")"}
                </label>
              );
            })}
          </fieldset>
          <p>
            {tr(
              "A mentés csak a kijelölt címkéket írja a fájlba. A tempó felezve vagy duplázva is megjelenhet.",
            )}
          </p>
        </>
      )}
      {batch && (
        <p>
          {tr(
            "Csak az üres mezők kapnak javaslatot. A fájlok a címkeszerkesztőben menthetők.",
          )}
        </p>
      )}
      {result && batch && (
        <p>
          {tr("Javaslatot kapott fájlok:")} {result.updated} / {jobs.length}
        </p>
      )}
      {failures.length > 0 && (
        <details>
          <summary>
            {tr("Hibák")} ({failures.length})
          </summary>
          {failures.map((v, i) => (
            <p key={i}>{v}</p>
          ))}
        </details>
      )}
      {error && <p role="alert">{error}</p>}
      <div className="flex justify-end gap-3 mt-4">
        <button disabled={pending} onClick={() => close()}>
          {result || error ? tr("Bezárás") : tr("Megszakítás")}
        </button>
        {result && !batch && (
          <button
            className="primary"
            disabled={pending || !Object.keys(selected).length}
            onClick={save}
          >
            {tr("Mentés")}
          </button>
        )}
      </div>
    </dialog>
  );
}
