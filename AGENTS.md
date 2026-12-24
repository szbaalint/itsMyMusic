# Projektutasítások

## Változásnapló

- Minden új funkcióval és felhasználót érintő javítással együtt frissítsd a gyökérben lévő `changelog.md` fájlt. Angolul, rövid felsorolásban írd le, mi változott a felhasználó számára.
- A legújabb verzió legyen legfelül. A `## X.Y.Z` címsor egyezzen a `manifest.MF` verziószámával. Az aktuális verzió bejegyzéseit fejlesztés közben tartsd naprakészen, a korábbi kiadásokat őrizd meg.
- Verziónként egyetlen `## X.Y.Z` szakaszt vezess. Az azonos verzióhoz tartozó összes commit és push változásait ebben a közös listában gyűjtsd. A címsorba ne kerüljön commitazonosító.
- Kiadás előtt ellenőrizd a generált leírást a `python3 .github/release_notes.py` paranccsal.

## Tesztelés ebben a sandboxban

Ne futtass böngészős teszteket, helyi Spotify-teszteket vagy más natív E2E-teszteket. Ezeket a felhasználó végzi. Az itsMyMusic Go-tesztjeinél hagyd ki az internal/spotify csomagot.

## Standalone EXE

Minden változtatás után, a feladat lezárása előtt fordítsd újra a frontendet és a Windows x64 alkalmazást. A projekt gyökeréből futtasd az alábbi parancsokat, hogy a felhasználó közvetlenül tesztelhesse a friss `itsMyMusic-portable.exe` fájlt.

```sh
(cd frontend && node node_modules/vite/bin/vite.js build) &&
GOCACHE=/tmp/imm-cache GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags desktop,production -ldflags="-s -w -H windowsgui" -o itsMyMusic.exe . &&
cp itsMyMusic.exe itsMyMusic-portable.exe &&
cmp itsMyMusic.exe itsMyMusic-portable.exe
```

Sikertelen fordítás vagy másolás esetén jelezd, ha a hordozható EXE nem frissült.
