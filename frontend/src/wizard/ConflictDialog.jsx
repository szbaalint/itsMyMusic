import { tr } from "../i18n.js";
import React, { useEffect, useRef, useState } from "react";
import { Play } from "lucide-react";
import { Player, playable } from "../components/Player.jsx";
import { size } from "../lib/format.js";

export function ConflictDialog({
  conflicts,
  lib,
  listen,
  audition,
  closePlayer,
  resolve,
  reject,
  pending,
  error,
  saved,
}) {
  const ref = useRef(null);
  useEffect(() => {
    const el = ref.current;
    el.showModal();
    return () => el.close();
  }, []);
  const [choices, setChoices] = useState(() =>
    conflicts.map(({ Target, Versions }) => {
      const name = Target.split(/[\\/]/).pop();
      const dot = name.lastIndexOf(".");
      const base = dot > 0 ? name.slice(0, dot) : name;
      const ext = name.slice(base.length);
      return {
        Keep: null,
        Names: Versions.map((_, j) =>
          j ? base + " (" + (j + 1) + ")" + ext : name,
        ),
      };
    }),
  );
  function update(i, changes) {
    setChoices((prev) =>
      prev.map((c, index) => (index === i ? { ...c, ...changes } : c)),
    );
  }
  const ready = choices.every(
    (c) => c.Keep !== null && (c.Keep !== 0 || c.Names.every((n) => n.trim())),
  );
  return (
    <dialog
      ref={ref}
      className="conflicts"
      aria-labelledby="conflict-heading"
      onCancel={(e) => {
        e.preventDefault();
        if (!pending) reject();
      }}
    >
      <h2 id="conflict-heading">
        {tr("Eltérő fájlok azonos célnévvel (")}
        {conflicts.length})
      </h2>
      <p>
        {tr(
          "Válaszd ki, mi maradjon meg. A fájlok csak a következő előnézet elfogadásakor változnak.",
        )}
        {saved > 0 && " " + tr("A már mentett címkék megmaradnak.")}
      </p>
      <div className="conflict-list">
        {conflicts.map(({ Target, Versions }, i) => {
          const { Keep, Names } = choices[i];
          return (
            <fieldset key={Target} disabled={pending}>
              <legend>{Target}</legend>
              {Versions.map(({ FileID, Source }, j) => {
                const row = lib.rows[FileID];
                return (
                  <div key={Source} className="version-row">
                    <label>
                      <input
                        type="radio"
                        name={"keep" + i}
                        checked={Keep === j + 1}
                        onChange={() => update(i, { Keep: j + 1 })}
                      />
                      <span>
                        {j + 1}
                        {tr(". változat megtartása önmagában")}{" "}
                        <small>{size(row.Size)}</small>
                        <br />
                        {Source}
                      </span>
                    </label>
                    {playable(row) && (
                      <button
                        aria-pressed={audition?.entry.ID === FileID}
                        onClick={() => listen(row)}
                        aria-label={tr("Belehallgatás:") + " " + Source}
                      >
                        <Play />
                        {tr("Belehallgatás")}
                      </button>
                    )}
                  </div>
                );
              })}
              <label>
                <input
                  type="radio"
                  name={"keep" + i}
                  checked={Keep === 0}
                  onChange={() => update(i, { Keep: 0 })}
                />
                {Versions.length === 2 ? tr("Mindkettő") : tr("Mindegyik")}{" "}
                {tr("megtartása külön néven")}
              </label>
              {Keep === 0 &&
                Names.map((name, j) => (
                  <label key={j}>
                    {j + 1}.
                    <input
                      type="text"
                      aria-label={tr("Új név:") + " " + Versions[j].Source}
                      maxLength={255}
                      value={name}
                      onChange={(e) =>
                        update(i, {
                          Names: Names.map((old, k) =>
                            k === j ? e.target.value : old,
                          ),
                        })
                      }
                    />
                  </label>
                ))}
              {Keep > 0 && (
                <div className="discard-warning">
                  {tr(
                    "A többi változat a sikeres áthelyezés után a Lomtárba kerül.",
                  )}
                </div>
              )}
            </fieldset>
          );
        })}
      </div>
      {audition && (
        <Player key={audition.key} track={audition} close={closePlayer} />
      )}
      {error && <p role="alert">{error}</p>}
      <div className="wizard-actions">
        <button disabled={pending} onClick={reject}>
          {tr("Művelet megszakítása")}
        </button>
        <button
          className="primary"
          disabled={pending || !ready}
          onClick={() =>
            resolve(
              choices.map(({ Keep, Names }) => ({
                Keep,
                Names: Keep === 0 ? Names : [],
              })),
            )
          }
        >
          {tr("Tovább az előnézethez")}
        </button>
      </div>
    </dialog>
  );
}
