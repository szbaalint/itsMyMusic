import { ConflictDialog } from "./ConflictDialog.jsx";
import { setAvailability } from "../lib/catalog.js";
import { X } from "lucide-react";
import { IconButton } from "../components/Brand.jsx";
import React, { useState, useEffect, useRef } from "react";
import { count, size, toggled } from "../lib/format.js";
import { Tree } from "../components/Tree.jsx";
import { SelectionOverview } from "./SelectionOverview.jsx";
import { ProposalTree } from "./ProposalTree.jsx";
import "./wizard.css";
import { TagReview, hasChanges } from "./TagReview.jsx";

export function Wizard({
  lib,
  initialFolders,
  audition,
  listen,
  closePlayer,
  active,
  onFinish,
  inspect,
  desktop,
  setBusy,
  onApplied,
  onSaved,
}) {
  const [step, setStep] = useState(1);
  const [checked, setChecked] = useState(() => new Set(initialFolders));
  const [wizardExpanded, setWizardExpanded] = useState(() => {
    const ids = new Set();
    for (const id of initialFolders) {
      for (
        let row = lib.rows[id];
        row && !ids.has(row.ID);
        row = lib.rows[row.Parent]
      )
        ids.add(row.ID);
    }
    return ids;
  });
  const firstTree = useRef(null);
  useEffect(() => {
    firstTree.current
      ?.querySelector("input:checked")
      ?.scrollIntoView({ block: "nearest" });
  }, []);
  const [cloudFiles, setCloudFiles] = useState(null);
  const [overview, setOverview] = useState(false);
  const [saved, setSaved] = useState(null);
  const [groupByArtist, setGroupByArtist] = useState(true);
  const [collection, setCollection] = useState(false);
  const [folderName, setFolderName] = useState("");
  const [albumChoice, setAlbumChoice] = useState(null);
  const groupByAlbum = albumChoice ?? !collection;
  const mainFolder = collection ? folderName.trim() : "";
  const [review, setReview] = useState(null);
  const [plan, setPlan] = useState(null);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [previewError, setPreviewError] = useState("");
  const outdated =
    plan &&
    (plan.GroupByAlbum !== groupByAlbum ||
      plan.GroupByArtist !== groupByArtist ||
      plan.Collection !== collection ||
      plan.MainFolder !== mainFolder);
  const desired = useRef();
  desired.current = JSON.stringify([
    collection,
    mainFolder,
    groupByArtist,
    groupByAlbum,
  ]);
  // Serialize revisions: each request needs the ID returned by its predecessor.
  useEffect(() => {
    if (step !== 3 || !outdated || refreshing || pending || previewError)
      return;
    const timer = setTimeout(
      async () => {
        setRefreshing(true);
        try {
          setPlan(
            await desktop.RefreshFolders(
              plan.ID,
              collection,
              mainFolder,
              groupByArtist,
              groupByAlbum,
            ),
          );
        } catch (e) {
          if (
            desired.current ===
            JSON.stringify([
              collection,
              mainFolder,
              groupByArtist,
              groupByAlbum,
            ])
          )
            setPreviewError(String(e));
        } finally {
          setRefreshing(false);
        }
      },
      collection !== plan.Collection ||
        groupByArtist !== plan.GroupByArtist ||
        groupByAlbum !== plan.GroupByAlbum
        ? 0
        : 220,
    );
    return () => clearTimeout(timer);
  }, [
    step,
    plan,
    outdated,
    collection,
    groupByArtist,
    groupByAlbum,
    mainFolder,
    refreshing,
    pending,
    previewError,
    desktop,
  ]);

  async function run(message, action) {
    if (pending) return;
    setError("");
    setPreviewError("");
    setPending(true);
    setBusy(message);
    try {
      await action();
    } catch (e) {
      setError(String(e));
    } finally {
      setBusy("");
      setPending(false);
    }
  }
  function next() {
    run("Elérhetőség ellenőrzése…", async () => {
      const files = await desktop.CloudFiles([...checked]);
      if (files.length) setCloudFiles(files);
      else await preview();
    });
  }
  async function preview() {
    setBusy("Zenei címkék elemzése…");
    const batch = await desktop.ReviewTags([...checked]);
    setReview(batch);
    setCloudFiles(null);
    setOverview(false);
    setStep(2);
  }
  async function previewFolders() {
    setBusy("Mappák újrarendezésének tervezése…");
    setPlan(
      await desktop.PreviewFolders(
        [...checked],
        collection,
        mainFolder,
        groupByArtist,
        groupByAlbum,
      ),
    );
  }
  async function editTag(fileID, field, value) {
    setPending(true);
    try {
      const updated = await desktop.EditTag(review.ID, fileID, field, value);
      setReview((current) => ({
        ...current,
        Rows: current.Rows.map((row) => (row.ID === fileID ? updated : row)),
      }));
    } finally {
      setPending(false);
    }
  }
  function advance(save) {
    run(save ? "Címkék mentése…" : "Továbblépés…", async () => {
      if (save) {
        const unsubscribe = window.runtime.EventsOn(
          "optimization:save",
          (done, total) => setBusy("Címkék mentése · " + done + " / " + total),
        );
        let result;
        try {
          result = await desktop.SaveTags(review.ID);
        } finally {
          unsubscribe();
        }
        setSaved((previous) => ({
          ...result,
          Saved: (previous?.Saved ?? 0) + result.Saved,
        }));
        onSaved(result);
      } else {
        await desktop.DiscardReview(review.ID);
      }
      setReview(null);
      setStep(3);
      await previewFolders();
    });
  }
  function proceed(download) {
    run("Elemzés előkészítése…", async () => {
      const failures = [];
      if (download) {
        const progress = (done) =>
          setBusy("Letöltés · " + done + " / " + cloudFiles.length);
        progress(0);
        const unsubscribe = window.runtime.EventsOn(
          "optimization:download",
          progress,
        );
        try {
          const results = await desktop.DownloadFiles(cloudFiles);
          for (const result of results) {
            const entry = lib.rows[result.ID];
            setAvailability(lib.rows, entry, result.Availability);
            if (result.Error || result.Availability !== "Letöltve") {
              failures.push(
                [entry.Name, result.Error].filter(Boolean).join(" – "),
              );
            }
          }
        } finally {
          unsubscribe();
        }
      }
      await preview();
      if (failures.length)
        setError(
          "Sikertelen letöltések: " +
            count(failures.length) +
            " · " +
            failures[0],
        );
    });
  }
  function choose(index, value) {
    run("Előnézet frissítése…", async () =>
      setPlan(await desktop.ChooseAlbum(plan.ID, index, value)),
    );
  }
  function resolve(decisions) {
    run("Ütközések ellenőrzése…", async () => {
      const next = await desktop.ResolveConflicts(plan.ID, decisions);
      if (audition) closePlayer();
      setPlan(next);
    });
  }
  function back() {
    run("Visszalépés…", async () => {
      if (step === 3) {
        if (plan) await desktop.RejectFolders(plan.ID);
        setPlan(null);
        await preview();
        return;
      }
      await desktop.DiscardReview(review.ID);
      setReview(null);
      setStep(1);
    });
  }
  function reject() {
    if (audition) closePlayer();
    run("Előnézet bezárása…", async () => {
      if (review) await desktop.DiscardReview(review.ID);
      if (plan) await desktop.RejectFolders(plan.ID);
      await onFinish(saved);
    });
  }
  function accept() {
    run("Fájlok áthelyezése…", async () => {
      const result = await desktop.ApplyFolders(plan.ID);
      await onApplied(result);
    });
  }
  if (!active) return null;
  const canSave = review?.Rows.some(hasChanges);
  return (
    <div className={review ? "wizard review-mode" : "wizard"}>
      <div className="flex items-center justify-between">
        <strong>{step}. lépés / 3</strong>
        <IconButton
          icon={X}
          label="Varázsló bezárása"
          onClick={reject}
          disabled={pending || refreshing}
        />
      </div>
      <h2>
        {cloudFiles
          ? "Felhős fájlok"
          : step === 1
            ? "Mappák kiválasztása"
            : step === 2
              ? "Címkék javítása"
              : "Mappák újrarendezése"}
      </h2>
      {saved && (
        <div role="status" className="save-summary">
          Módosított fájlok: {count(saved.Saved)}.{" "}
          {saved.Saved > 0 && "Az átugrás a mentett címkéket megtartja."}
          {saved.Failures.length > 0 && (
            <details>
              <summary>
                Sikertelen mentések ({count(saved.Failures.length)})
              </summary>
              {saved.Failures.map((failure, index) => (
                <div key={index}>{failure}</div>
              ))}
            </details>
          )}
        </div>
      )}
      {step === 1 && !cloudFiles ? (
        overview ? (
          <SelectionOverview inspect={inspect} lib={lib} checked={checked} />
        ) : (
          <>
            <p>
              Jelöld ki az elemzendő mappákat. Az almappákat külön jelölheted
              be.
            </p>
            <div className="tree" ref={firstTree}>
              <Tree
                entry={lib.rows[0]}
                expanded={wizardExpanded}
                toggle={(id) => setWizardExpanded((old) => toggled(old, id))}
                checked={checked}
                onCheck={(id) => setChecked((old) => toggled(old, id))}
              />
            </div>
          </>
        )
      ) : cloudFiles ? (
        <>
          <p>
            A kijelölésben {count(cloudFiles.length)} csak felhőben elérhető
            fájl van (
            {size(cloudFiles.reduce((sum, id) => sum + lib.rows[id].Size, 0))}).
            Letöltöd őket az elemzés előtt? A letöltött fájlok az előnézet
            elutasításakor is a gépen maradhatnak.
          </p>
          <ul className="tree">
            {cloudFiles.map((id) => (
              <li key={id}>
                {lib.rows[id].Name} · {lib.rows[id].Folder}
              </li>
            ))}
          </ul>
        </>
      ) : review ? (
        <>
          <TagReview
            onReset={(field) =>
              run("Oszlop visszaállítása…", async () =>
                setReview(await desktop.ResetTagColumn(review.ID, field)),
              )
            }
            rows={review.Rows}
            lib={lib}
            onEdit={editTag}
            pending={pending}
          />
        </>
      ) : step === 3 ? (
        <>
          <div className="collection-options">
            <label>
              <input
                type="checkbox"
                checked={groupByArtist}
                disabled={pending}
                onChange={(event) => {
                  setPreviewError("");
                  setGroupByArtist(event.target.checked);
                }}
              />
              Csoportosítás előadó szerint
            </label>
            <label title="Hiányzó albumcím esetén a célmappa az Unknown Album.">
              <input
                type="checkbox"
                checked={groupByAlbum}
                disabled={pending}
                onChange={(event) => {
                  setPreviewError("");
                  setAlbumChoice(event.target.checked);
                }}
              />
              Csoportosítás album szerint
            </label>
            <label>
              <input
                type="checkbox"
                checked={collection}
                disabled={pending}
                onChange={(event) => {
                  setPreviewError("");
                  setCollection(event.target.checked);
                }}
              />{" "}
              Gyűjtőmappa
            </label>
            {collection && (
              <>
                <label>
                  Főmappa (opcionális)
                  <input
                    type="text"
                    maxLength={255}
                    disabled={pending}
                    placeholder="Pl. Kislemezek"
                    value={folderName}
                    onChange={(e) => {
                      setPreviewError("");
                      setFolderName(e.target.value);
                    }}
                  />
                </label>
                <span>
                  Célmappa a katalógusban:{" "}
                  {[
                    mainFolder,
                    groupByArtist && "Előadó",
                    groupByAlbum && "Album",
                  ]
                    .filter(Boolean)
                    .join("\\") || "Gyökérmappa"}
                </span>
              </>
            )}
          </div>

          {previewError ? (
            <p role="alert">{previewError}</p>
          ) : refreshing || outdated ? (
            <p role="status">Előnézet frissítése…</p>
          ) : (
            plan && <ProposalTree plan={plan} root={lib.Root} choose={choose} />
          )}
        </>
      ) : null}
      {plan?.Conflicts?.length && !outdated && !refreshing ? (
        <ConflictDialog
          key={plan.ID}
          {...{
            lib,
            audition,
            listen,
            closePlayer,
            pending,
            error,
            resolve,
            reject,
          }}
          conflicts={plan.Conflicts}
          saved={saved?.Saved}
        />
      ) : (
        error && <p role="alert">{error}</p>
      )}
      <div className="wizard-actions">
        {cloudFiles ? (
          <>
            <button disabled={pending} onClick={() => setCloudFiles(null)}>
              Vissza
            </button>
            <button disabled={pending} onClick={() => proceed(false)}>
              Kihagyás
            </button>
            <button
              className="primary"
              disabled={pending}
              onClick={() => proceed(true)}
            >
              Letöltés és elemzés
            </button>
          </>
        ) : review ? (
          <>
            <button disabled={pending || refreshing} onClick={back}>
              Vissza
            </button>
            {canSave && (
              <button disabled={pending} onClick={() => advance(false)}>
                Átugrás
              </button>
            )}
            <button
              className={canSave ? "primary" : "secondary"}
              disabled={pending}
              onClick={() => advance(canSave)}
            >
              {canSave ? "Módosítás és tovább" : "Tovább"}
            </button>
          </>
        ) : step === 3 ? (
          <>
            <button disabled={pending || refreshing} onClick={back}>
              Vissza
            </button>
            <button disabled={pending || refreshing} onClick={reject}>
              Átugrás
            </button>
            {plan ? (
              <button
                className="primary"
                disabled={
                  pending ||
                  refreshing ||
                  outdated ||
                  !!plan.Conflicts?.length ||
                  !plan.Count
                }
                onClick={accept}
              >
                Elfogadás és áthelyezés{" "}
                {!outdated && !refreshing && "(" + count(plan.Count) + ")"}
              </button>
            ) : (
              <button
                disabled={pending}
                onClick={() => run("Tervezés…", previewFolders)}
              >
                Újrapróbálás
              </button>
            )}
          </>
        ) : (
          <>
            <span>Kijelölve: {count(checked.size)} mappa</span>
            <button
              disabled={pending || !checked.size}
              onClick={() => setOverview(!overview)}
            >
              {overview ? "Kijelölés" : "Fájlok áttekintése"}
            </button>
            <button
              disabled={!checked.size || pending}
              className="primary"
              onClick={next}
            >
              Következő
            </button>
          </>
        )}
      </div>
    </div>
  );
}
