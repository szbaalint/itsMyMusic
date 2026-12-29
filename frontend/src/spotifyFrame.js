// Runs on its own loopback origin, without the desktop API. The parent
// transfers a private port for this one track, never a token in the URL.
window.addEventListener("message", function start(event) {
  if (event.source !== parent || !event.ports[0] || !event.data?.uri) return;
  window.removeEventListener("message", start);
  const channel = event.ports[0];
  const uri = event.data.uri;
  const send = (data) => channel.postMessage(data);
  const fail = (code) => send({ error: code });
  let player,
    device,
    started = false,
    pendingToken;
  const abort = new AbortController();
  function stop() {
    abort.abort();
    player?.disconnect();
    channel.close();
  }
  window.addEventListener("pagehide", stop, { once: true });
  function token() {
    if (!pendingToken) {
      let resolve;
      const promise = new Promise((done) => {
        resolve = done;
      });
      pendingToken = { promise, resolve };
      send({ token: true });
    }
    return pendingToken.promise;
  }
  async function play() {
    const access = await token();
    if (abort.signal.aborted) return;
    // Control the user's authenticated Spotify device. Audio stays in the SDK.
    const response = await fetch(
      "https://api.spotify.com/v1/me/player/play?device_id=" +
        encodeURIComponent(device),
      {
        method: "PUT",
        headers: {
          Authorization: "Bearer " + access,
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ uris: [uri] }),
        signal: abort.signal,
        redirect: "error",
      },
    );
    if (!response.ok)
      fail(
        response.status === 401
          ? "auth"
          : response.status === 403
            ? "denied"
            : "playback",
      );
    else started = true;
  }
  function report(state) {
    if (!state) return;
    const song = state.track_window.current_track;
    if (song.uri !== uri && song.linked_from?.uri !== uri) {
      if (started) fail("ended");
      return;
    }
    send({
      state: {
        playing: !state.paused,
        position: state.position / 1000,
        duration: state.duration / 1000,
        cover: song.album?.images?.[0]?.url,
      },
    });
  }
  channel.onmessage = async ({ data }) => {
    if (data.access) {
      pendingToken?.resolve(data.access);
      pendingToken = null;
      return;
    }
    try {
      if (data.action === "close") return stop();
      if (!player) return;
      if (data.action === "toggle") {
        await player.activateElement();
        if (started) await player.togglePlay();
        else await play();
      }
      if (data.action === "seek")
        await player.seek(Math.round(data.seconds * 1000));
      if (data.action === "poll" && started)
        report(await player.getCurrentState());
    } catch {
      fail("playback");
    }
  };
  window.onSpotifyWebPlaybackSDKReady = async () => {
    try {
      player = new Spotify.Player({
        name: "itsMyMusic",
        getOAuthToken: (callback) => token().then(callback),
      });
      player.addListener("initialization_error", () => fail("init"));
      player.addListener("authentication_error", () => fail("auth"));
      player.addListener("account_error", () => fail("premium"));
      player.addListener("playback_error", () => fail("playback"));
      player.addListener("not_ready", () => fail("offline"));
      player.addListener("autoplay_failed", () => send({ blocked: true }));
      player.addListener("player_state_changed", report);
      player.addListener("ready", ({ device_id }) => {
        device = device_id;
        play().catch(() => fail("playback"));
      });
      if (!(await player.connect())) fail("init");
    } catch {
      fail("init");
    }
  };
  const script = document.createElement("script");
  script.src = "https://sdk.scdn.co/spotify-player.js";
  script.onerror = () => fail("load");
  document.head.append(script);
});
