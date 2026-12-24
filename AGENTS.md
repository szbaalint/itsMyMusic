# Projektutasítások

## Változásnapló

- Minden új funkcióval és felhasználót érintő javítással együtt frissítsd a gyökérben lévő `changelog.md` fájlt. Magyarul, rövid felsorolásban írd le, mi változott a felhasználó számára.
- A legújabb verzió legyen legfelül. A `## X.Y.Z` címsor egyezzen a `manifest.MF` verziószámával. Az aktuális verzió bejegyzéseit fejlesztés közben tartsd naprakészen, a korábbi kiadásokat őrizd meg.
- Ha ugyanaz a verziószám újra megjelenik eltérő tartalommal, a korábbi szakasz címéhez add hozzá a kiadás 12 karakteres commitazonosítóját zárójelben, például `## 0.2.1 (58d0dc983737)`. Az új szakasz címe csak a verziószámot tartalmazza.
- Kiadás előtt ellenőrizd a generált leírást a `python3 .github/release_notes.py` paranccsal.

## Tesztelés ebben a sandboxban

Ne futtass böngészős teszteket, helyi Spotify-teszteket vagy más natív E2E-teszteket. Ezeket a felhasználó végzi. Az itsMyMusic Go-tesztjeinél hagyd ki az internal/spotify csomagot.
