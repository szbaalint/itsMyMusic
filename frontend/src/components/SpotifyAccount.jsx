import { tr, message } from "../i18n.js";
import React, { useEffect, useState } from "react";
import { CheckCircle, LoaderCircle } from "lucide-react";
import { SpotifyIcon } from "./SpotifyLink.jsx";

export function SpotifyAccount({
  desktop,
  changed,
  connecting,
  setConnecting,
}) {
  const [status, setStatus] = useState(null);
  const [error, setError] = useState("");
  useEffect(() => {
    desktop
      .SpotifyStatus()
      .then(setStatus)
      .catch((e) => setError(message(String(e))));
  }, [desktop]);
  async function connect() {
    setConnecting(true);
    setError("");
    try {
      if (status.Connected) await desktop.SpotifyLogout();
      else await desktop.SpotifyLogin();
      const next = await desktop.SpotifyStatus();
      setStatus(next);
      changed();
    } catch (e) {
      setError(message(String(e)));
    } finally {
      setConnecting(false);
    }
  }
  return (
    <fieldset className="spotify-account">
      <legend>Spotify</legend>
      {status && (
        <>
          {!status.Connected && (
            <>
              <label htmlFor="client-id">Spotify Client ID</label>
              <input id="client-id" value={status.ClientID} readOnly />
            </>
          )}
          <div className="flex items-center gap-2 mt-3">
            {status.Connected && (
              <span className="flex items-center gap-2 audio" role="status">
                <CheckCircle />
                {tr("Összekapcsolva")}
              </span>
            )}
            <button
              type="button"
              className={status.Connected ? "ml-auto" : "primary"}
              disabled={connecting}
              onClick={connect}
            >
              {connecting ? (
                <LoaderCircle className="animate-spin" />
              ) : (
                <SpotifyIcon />
              )}
              {status.Connected
                ? tr("Kijelentkezés")
                : connecting
                  ? tr("Engedélyezés a böngészőben…")
                  : tr("Spotify összekapcsolása")}
            </button>
            {connecting && !status.Connected && (
              <button
                type="button"
                onClick={() => desktop.CancelSpotifyLogin()}
              >
                {tr("Megszakítás")}
              </button>
            )}
          </div>
          <p>
            {tr(
              "A fiók kapcsolata azonnal változik, a Mentés gombtól függetlenül.",
            )}
          </p>
        </>
      )}
      <p>{tr("A beépített Spotify-lejátszáshoz Premium-fiók szükséges.")}</p>
      {error && <p role="alert">{error}</p>}
    </fieldset>
  );
}
