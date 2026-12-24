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
      .catch((e) => setError(String(e)));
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
      setError(String(e));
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
      onSaved();
      close();
    } catch (e) {
      setError(String(e));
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
        <h2 id="settings-title">Beállítások</h2>
        <IconButton
          icon={X}
          label="Bezárás"
          onClick={close}
          disabled={waiting}
        />
      </div>
      {values ? (
        <form onSubmit={save}>
          <SpotifyAccount
            desktop={desktop}
            changed={onSpotifyChange}
            connecting={connecting}
            setConnecting={setConnecting}
          />
          <fieldset disabled={waiting}>
            <legend>Letöltések</legend>
            <label>
              <input
                type="checkbox"
                checked={values.Parallel}
                onChange={(e) => update("Parallel", e.target.checked)}
              />
              Párhuzamos letöltés
            </label>
            {values.Parallel && (
              <label>
                Letöltési szálak száma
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
            <legend>Frissítések</legend>
            <label>
              <input
                type="checkbox"
                checked={values.CheckUpdates}
                onChange={(e) => update("CheckUpdates", e.target.checked)}
              />
              Frissítések ellenőrzése
            </label>
            <label htmlFor="update-url">Update cím</label>
            <input
              id="update-url"
              type="url"
              required={values.CheckUpdates}
              value={values.UpdateURL}
              onChange={(e) => update("UpdateURL", e.target.value)}
              placeholder="https://github.com/szbaalint/itsMyMusic/releases"
            />
            <p>
              Indításkor és mentés után ellenőrizzük a GitHub-kiadásokat.
              A felső sávban megjelenő nyíl letölti és elindítja a telepítőt.
              Sikeres indításkor az itsMyMusic bezárul. Csak megbízható
              GitHub-tárolót adj meg.
            </p>
          </fieldset>
          <fieldset disabled={waiting}>
            <legend>Home mappa</legend>
            <div className="flex gap-2">
              <input
                type="text"
                required
                aria-label="Home mappa"
                value={values.Home}
                onChange={(e) => update("Home", e.target.value)}
              />
              <button type="button" onClick={choose}>
                <FolderOpen />
                Tallózás
              </button>
            </div>
            <p>
              Mappaváltáskor az alkalmazás ide másolja a beállításokat, a
              legutóbbi mappa útvonalát, a lejátszási listákat és az
              optimalizálási jelöléseket.
            </p>
          </fieldset>
          <div className="flex justify-end gap-3">
            <button type="button" disabled={waiting} onClick={close}>
              Mégse
            </button>
            <button className="primary" disabled={waiting} type="submit">
              Mentés
            </button>
          </div>
        </form>
      ) : (
        !error && <p>Betöltés…</p>
      )}
      {error && <p role="alert">{error}</p>}
    </dialog>
  );
}
