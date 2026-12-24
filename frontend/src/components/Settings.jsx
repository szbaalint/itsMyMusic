import { tr, message } from "../i18n.js";
import { SpotifyAccount } from "./SpotifyAccount.jsx";
import React, { useEffect, useRef, useState } from "react";
import { FolderOpen, X } from "lucide-react";
import { IconButton } from "./Brand.jsx";
import "./settings.css";

export function Settings({ desktop, close, onSaved, onSpotifyChange }) {
  const dialog = useRef(null);
  const [values, setValues] = useState(null);
  const [error, setError] = useState("");
  const [saving, setWaiting] = useState(false);
  const [connecting, setConnecting] = useState(false);
  const waiting = saving || connecting;
  useEffect(() => {
    dialog.current.showModal();
    desktop
      .Preferences()
      .then(setValues)
      .catch((e) => setError(message(String(e))));
  }, [desktop]);
  function update(key, value) {
    setValues((current) => ({ ...current, [key]: value }));
    setError("");
  }
  async function choose() {
    setWaiting(true);
    try {
      const path = await desktop.ChooseHome();
      if (path) update("Home", path);
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setWaiting(false);
    }
  }
  async function save(event) {
    event.preventDefault();
    setWaiting(true);
    try {
      await desktop.SavePreferences({
        ...values,
        Threads: Number(values.Threads),
      });
      onSaved(values.Language);
      close();
    } catch (e) {
      setError(message(String(e)));
      setWaiting(false);
    }
  }
  return (
    <dialog
      ref={dialog}
      className="settings-page"
      aria-labelledby="settings-title"
      onCancel={(event) => {
        event.preventDefault();
        if (!waiting) close();
      }}
    >
      <div className="flex items-center justify-between">
        <h2 id="settings-title">{tr("Beállítások")}</h2>
        <IconButton
          icon={X}
          label={tr("Bezárás")}
          onClick={close}
          disabled={waiting}
        />
      </div>
      {values ? (
        <form onSubmit={save}>
          <fieldset disabled={waiting}>
            <legend>{tr("Nyelv")}</legend>
            <select
              aria-label={tr("Nyelv kiválasztása")}
              value={values.Language}
              onChange={(e) => update("Language", e.target.value)}
            >
              <option value="en" lang="en">
                English
              </option>
              <option value="hu" lang="hu">
                Magyar
              </option>
            </select>
          </fieldset>
          <SpotifyAccount
            desktop={desktop}
            changed={onSpotifyChange}
            connecting={connecting}
            setConnecting={setConnecting}
          />
          <fieldset disabled={waiting}>
            <legend>{tr("Letöltések")}</legend>
            <label>
              <input
                type="checkbox"
                checked={values.Parallel}
                onChange={(e) => update("Parallel", e.target.checked)}
              />
              {tr("Párhuzamos letöltés")}
            </label>
            {values.Parallel && (
              <label>
                {tr("Letöltési szálak száma")}
                <input
                  type="number"
                  min="1"
                  max="32"
                  step="1"
                  required
                  value={values.Threads}
                  onChange={(e) => update("Threads", e.target.value)}
                />
              </label>
            )}
          </fieldset>
          <fieldset disabled={waiting}>
            <legend>{tr("Frissítések")}</legend>
            <label>
              <input
                type="checkbox"
                checked={values.CheckUpdates}
                onChange={(e) => update("CheckUpdates", e.target.checked)}
              />
              {tr("Frissítések ellenőrzése")}
            </label>
            <label htmlFor="update-url">{tr("Update cím")}</label>
            <input
              id="update-url"
              type="url"
              required={values.CheckUpdates}
              value={values.UpdateURL}
              onChange={(e) => update("UpdateURL", e.target.value)}
              placeholder="https://github.com/szbaalint/itsMyMusic/releases"
            />
            <p>
              {tr(
                "Indításkor és mentés után ellenőrizzük a GitHub-kiadásokat. A felső sávban megjelenő nyíl letölti és elindítja a telepítőt. Sikeres indításkor az itsMyMusic bezárul. Csak megbízható GitHub-tárolót adj meg.",
              )}
            </p>
          </fieldset>
          <fieldset disabled={waiting}>
            <legend>{tr("Home mappa")}</legend>
            <div className="flex gap-2">
              <input
                type="text"
                required
                aria-label={tr("Home mappa")}
                value={values.Home}
                onChange={(e) => update("Home", e.target.value)}
              />
              <button type="button" onClick={choose}>
                <FolderOpen />
                {tr("Tallózás")}
              </button>
            </div>
            <p>
              {tr(
                "Mappaváltáskor az alkalmazás ide másolja a beállításokat, a legutóbbi mappa útvonalát, a lejátszási listákat és az optimalizálási jelöléseket.",
              )}
            </p>
          </fieldset>
          <div className="flex justify-end gap-3">
            <button type="button" disabled={waiting} onClick={close}>
              {tr("Mégse")}
            </button>
            <button className="primary" disabled={waiting} type="submit">
              {tr("Mentés")}
            </button>
          </div>
        </form>
      ) : (
        !error && <p>{tr("Betöltés…")}</p>
      )}
      {error && <p role="alert">{error}</p>}
    </dialog>
  );
}
