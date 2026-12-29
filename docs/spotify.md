# Spotify összekapcsolása

A beépített Client ID használatához válaszd a **Beállítások → Spotify → Spotify összekapcsolása** lehetőséget. Fejlesztői módban az alkalmazás kezelőjének engedélyeznie kell a fiókodat.

## Saját Spotify-alkalmazás használata (opcionális)

1. A [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) felületén hozz létre saját alkalmazást. Ha a Spotify fejlesztői módban felhasználói engedélyezést kér, add hozzá a bejelentkezéshez használt fiókot is.
2. Az alkalmazás **Redirect URIs** beállításaihoz add hozzá az alábbi címet pontosan ebben a formában, és mentsd el.

   ```text
   http://127.0.0.1:43821/spotify/callback
   ```

3. A Windows felhasználói környezeti változói között állítsd be a `SPOTIFY_CLIENT_ID` értékét a Dashboardon látható Client ID-ra. Client Secret nem szükséges. Indítsd újra az alkalmazást. A változó törlésével visszaáll a beépített azonosító.
4. Az itsMyMusic alkalmazásban a **Beállítások → Spotify** részen kattints a **Spotify összekapcsolása** gombra. Ha korábban más azonosítóval jelentkeztél be, újra engedélyezned kell a kapcsolatot.
4. A Windows alapértelmezett böngészőjében jelentkezz be, majd engedélyezd a hozzáférést. A böngésző visszairányítja a választ az alkalmazásnak. Az itsMyMusic alkalmazásban a zöld pipa és az **Összekapcsolva** felirat jelzi a sikert. Az ablakot bezárhatod. A kapcsolat mentése azonnali, a többi beállítás mentésétől független.

## Beépített lejátszás (kísérleti)

A Spotify Web Playback SDK használatához Spotify Premium szükséges. Ha már korábban csatlakoztál, a **Beállítások → Spotify** részen jelentkezz ki, majd kapcsold össze újra a fiókodat. A lejátszáshoz a program a `streaming`, `user-read-email`, `user-read-private` és `user-modify-playback-state` jogosultságokat is kéri. Saját fejlesztői alkalmazásnál engedélyezd a Web Playback SDK használatát is.

Kattints duplán egy helyi fájl nélküli számra. Az itsMyMusic Spotify Connect-eszközként jelenik meg, így a másik eszközön futó lejátszás megállhat. Ha az automatikus indítás nem sikerül, kattints a lejátszás gombra. A védett tartalom támogatása a WebView2 környezettől függ. A **Megnyitás böngészőben** gombbal külön is megnyithatod a számot.

## Listák

A Spotifyban másold ki egy lista megosztási linkjét. Az itsMyMusic alkalmazásban nyisd meg a helyi listát, majd a neve melletti Spotify-ikonra kattintva illeszd be a teljes címet. Példa: `https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M`. A zöld Spotify-ikon a hivatkozást jelzi, a fiók állapota a Beállításokban látható.

Megnyitáskor a program a Spotify Web API-n keresztül lekéri a számokat. A helyi számok először a Spotify-számok előtt jelennek meg. A Spotify-sorban az ikon a kiterjesztés helyén látható, a méret és a mappa üres. A helyi fájlokra vonatkozó műveletek ezeken a sorokon nem érhetők el. A program nem tölt le zenét a Spotifyról.

Húzással közös sorrendet alakíthatsz ki. A program a helyi listában menti a sorrendet, a Spotify-fiókban nem módosít semmit. Az ismétlődő számok külön sorok. Új Spotify-számok a kézzel rendezett lista végére kerülnek. A hivatkozás eltávolítása vagy másik listára cserélése megtartja a helyi fájlok egymáshoz viszonyított sorrendjét. A **Kijelentkezés** törli a helyi hitelesítést, a listák hivatkozásai és a mentett sorrend megmaradnak.

## Hibaelhárítás

- Ha a visszatérési cím hibás, ellenőrizd a portot és a teljes útvonalat. A `localhost` és a végére tett perjel eltérő címet jelent. A bejelentkezéshez a helyi 43821-es portnak szabadnak kell lennie. Az engedélyezés három perc után lejár.
- A nyilvános megosztási link nem garantál hozzáférést a számokhoz. A Spotify alkalmazásmódjától és jogosultságaitól függően a tartalom lekérése saját vagy közösen szerkesztett listákra korlátozódhat. 403 vagy 404 esetén próbálj ki a bejelentkezett fiók által létrehozott listát, és ellenőrizd a fejlesztői alkalmazás hozzáférését. Hálózati hiba esetén a helyi számok továbbra is használhatók.
- 429 esetén várj az újrapróbálással. Ha a hozzáférés lejárt vagy visszavontad, jelentkezz be újra.

## Hitelesítés és tárolás

Az alkalmazás az [Authorization Code with PKCE](https://developer.spotify.com/personal/documentation/web-api/concepts/authorization-code-pkce-flow) folyamatot használja, egyszeri állapotértékkel és S256 kódellenőrzéssel. A helyi HTTP-kiszolgáló csak a visszacsatolási címen figyel a bejelentkezés idejére. A kért jogosultságok a listák olvasását szolgálják (`playlist-read-private`, `playlist-read-collaborative`). A program a megadott hivatkozás alapján kér le listát. Nem kér Spotify-írási jogosultságot.

A hozzáférési token csak a Go folyamat memóriájában él. A frissítési token és a Client ID a Windows-felhasználóhoz kötött DPAPI-védelemmel kerül a `%LOCALAPPDATA%\itsMyMusic\spotify.dpapi` fájlba. A Home mappa költöztetése nem viszi magával a hitelesítést. A `playlists.json` a hivatkozást és kézi rendezés után a sorrendhez szükséges azonosítókat tárolja. Ha a Spotify oldalán is vissza szeretnéd vonni az engedélyt, a [fiókod alkalmazáskezelőjében](https://www.spotify.com/account/apps/) teheted meg.

További dokumentáció: [visszatérési címek](https://developer.spotify.com/documentation/web-api/concepts/redirect_uri), [listaelemek](https://developer.spotify.com/documentation/web-api/reference/get-playlists-items), [alkalmazásmódok](https://developer.spotify.com/documentation/web-api/concepts/quota-modes).
