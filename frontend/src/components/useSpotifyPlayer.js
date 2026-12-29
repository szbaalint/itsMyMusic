import { useEffect, useRef, useState } from "react";
import { message, tr } from "../i18n.js";

const errors = {
  auth: "A lejátszáshoz jelentkezz ki, majd kapcsold össze újra a Spotify-fiókodat a Beállításokban.",
  init: "A Spotify-lejátszó nem indult el. Lehet, hogy a WebView2 nem támogatja a védett tartalom lejátszását.",
  premium: "A beépített Spotify-lejátszáshoz Premium-fiók szükséges.",
  denied:
    "A Spotify megtagadta a lejátszást. Ellenőrizd a Premium-előfizetést és az alkalmazás jogosultságait.",
  offline: "A Spotify-lejátszó kapcsolata megszakadt.",
  playback: "A Spotify nem tudta lejátszani ezt a számot.",
  load: "A Spotify Web Playback SDK betöltése nem sikerült.",
  ended: "A kiválasztott Spotify-szám lejátszása befejeződött.",
};

export function useSpotifyPlayer(url) {
  const port = useRef(null);
  const [state, setState] = useState({});
  useEffect(() => {
    if (!url) return;
    const api = window.go.main.Desktop;
    const frame = document.createElement("iframe");
    frame.setAttribute("sandbox", "allow-scripts allow-same-origin");
    frame.allow = "autoplay; encrypted-media";
    frame.tabIndex = -1;
    frame.setAttribute("aria-hidden", "true");
    frame.style.cssText =
      "position:fixed;width:1px;height:1px;opacity:0;pointer-events:none;border:0";
    let closed = false,
      poll;
    const timeout = setTimeout(() => fail(tr(errors.init)), 30000);
    function close() {
      if (closed) return;
      closed = true;
      clearTimeout(timeout);
      clearInterval(poll);
      port.current?.postMessage({ action: "close" });
      port.current?.close();
      port.current = null;
      frame.remove();
    }
    function fail(error) {
      if (closed) return;
      close();
      setState({ error });
    }
    async function init() {
      const origin = await api.SpotifyFrameURL();
      if (closed) return;
      frame.onload = () => {
        if (closed || port.current) return;
        const { port1, port2 } = new MessageChannel();
        port.current = port1;
        port1.onmessage = async ({ data }) => {
          if (closed) return;
          if (data.error)
            return fail(tr(errors[data.error] || errors.playback));
          if (data.token) {
            try {
              const access = await api.SpotifyPlaybackToken();
              if (!closed) port1.postMessage({ access });
            } catch (e) {
              fail(message(String(e)));
            }
          } else if (data.state || data.blocked) {
            clearTimeout(timeout);
            setState(data.blocked ? { blocked: true } : data.state);
            if (!poll)
              poll = setInterval(
                () => port1.postMessage({ action: "poll" }),
                1000,
              );
          }
        };
        frame.contentWindow.postMessage(
          { uri: "spotify:track:" + url.split("/").pop() },
          origin,
          [port2],
        );
      };
      frame.src = origin;
      document.body.append(frame);
    }
    init().catch((e) => fail(message(String(e))));
    return close;
  }, [url]);
  return {
    ...state,
    command: (action, seconds) =>
      port.current?.postMessage({ action, seconds }),
  };
}
