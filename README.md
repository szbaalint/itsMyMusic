# itsMyMusic

[Fejlesztői útmutató](docs/fejlesztes.md) · [Funkcióleírási sablon és példa](docs/funkcio-sablon.md)

## Grafikus kiadás

Az **itsMyMusic.exe** a Windows x64 grafikus változat. Az EXE tartalmazza a React felületet, és a Microsoft Edge WebView2 Runtime környezetet használja. Ha ez hiányzik, a [Microsoft oldaláról](https://developer.microsoft.com/microsoft-edge/webview2/) telepíthető. A futtatáshoz Go, Node.js és külön szerver nem szükséges.

A kezdőképernyőn válassz zenemappát, vagy nyisd meg a konzolos és a grafikus kiadás által közösen megjegyzett útvonalat. A bal oldali fa és a felső útvonal segít navigálni. A táblázat fejlécére kattintva rendezhetsz, az oszlophatárokat húzással méretezheted. Az oszlopok ikonjával beállíthatod a látható mezőket. A nézetbeállítások a program bezárásáig élnek.

### Beépített lejátszó

A Mappák, Találatok és a lejátszási listák nézetében dupla kattintással vagy jobb gombbal a **Lejátszás** menüponttal indíthatsz MP3-, WAV- és FLAC-fájlokat. A csak felhőben tárolt számok lejátszása adatforgalommal járhat. A Spotify-soroknál a lejátszáshoz helyi fájl szükséges. Összekapcsolt sorban a program az első lejátszható helyi változatot választja.

A bal oldali panel alján látható az előadó, a cím és az elérhető beágyazott borító. A gombbal szüneteltetheted vagy folytathatod a lejátszást, a csúszkával tekerhetsz. Mappa- és listaváltás közben a zene tovább szól. Az × leállítja a zenét és bezárja a lejátszót. A lejátszó az adott fájlt ideiglenes, csak ezen a gépen elérhető címen olvassa. A WAV támogatása a lejátszásra és a listákra terjed ki, a címkejavítás változatlanul kihagyja.

### Lejátszási listák

Gyűjtemény megnyitása után a bal oldali panelen válthatsz a **Könyvtár** és a **Lejátszási listák** között. A **+** gombbal hozz létre listát, a nevet Enterrel vagy a pipával mentheted. A listákat név vagy legutóbbi módosítás szerint rendezheted. Kattintással a főnézetben nyithatod meg a listát. Jobb kattintásra a **Megnyitás**, **Átnevezés** és **Törlés** menüpontok jelennek meg.

Zenefájlra jobb gombbal kattintva a **Részletek** menüponttal nyithatod meg az adatlapot. A **Hozzáadás listához** menüponttal vagy az eszköztár ikonjával meglévő vagy új listát választhatsz. Az adott listából a mínuszjellel veheted ki. A szám eltávolítása és a lista törlése érintetlenül hagyja a zenefájlokat.

A listában a Kulcs, BPM, Előadó, Cím, Album, Kiterjesztés, Hossz, Méret és Mappa oszlopok jelennek meg. Hiányzó cím esetén a fájlnév látható. A sorokat húzással rendezheted, a vonal mutatja a beillesztés helyét. Az Esc megszakítja a húzást. A sorrend listánként automatikusan mentődik.

A Home mappában található `playlists.json` fájl az elérési utakat tárolja. Az optimalizáláskor áthelyezett fájlok hivatkozásai automatikusan frissülnek. A gyűjteményen kívüli vagy külső programmal áthelyezett számokat a lista külön jelzi.

#### Számok párosítása

A kapcsolt listában a program az előadó és a cím alapján egy sorba rendezi a Spotify-számot és a hozzá illő helyi fájlokat. Hiányzó címkéknél az `Előadó - Cím` formájú fájlnevet is figyelembe veszi. A kiterjesztések mellett megjelenik a Spotify-ikon. A sor húzásakor a csoport együtt mozog, a fájlműveletek az első helyi változatra vonatkoznak.

A Spotify-számok és a párosított sorok jobb gombos menüjében a **Keresés a katalógusban** az előadó és a cím alapján a teljes beolvasott gyűjteményben keres. Az **Összekapcsolás** lehetőséggel választhatsz a lista szabad helyi fájljaiból. A közös soron a **Párosítás szerkesztése** vagy az **Összekapcsolás feloldása** érhető el. A feloldás után az adott Spotify-szám külön marad, amíg újra kézzel össze nem kapcsolod. A döntéseket a program listánként menti. A Spotify-lista cseréje vagy leválasztása törli a hozzá tartozó párosításokat.

#### Spotify-link

A megnyitott lista neve melletti szürke Spotify-ikonra kattintva elmentheted a publikus lista megosztási linkjét. A zöld ikonra kattintva a címet módosíthatod vagy a **Link törlése** gombbal eltávolíthatod. A **Beállítások → Spotify** részen kapcsolhatod össze a fiókodat böngészős engedélyezéssel. Ezután a megnyitott lista helyi és Spotify-számait együtt rendezheted. A sorrend csak az itsMyMusic alkalmazásban változik. [Beállítás, jogosultságok és hibaelhárítás](docs/spotify.md).

### Beállítások

A kezdőképernyő és a gyűjtemény fejlécében a fogaskerék nyitja meg a beállításokat. A **Mentés** után a következő letöltés már az új beállításokkal indul.

- **Párhuzamos letöltés** – alapból négy fájl tölthető le egyszerre. A szálak száma 1 és 32 között állítható. Kikapcsolva a letöltések egymás után futnak. A beállítás az optimalizáló varázslóra és a teljes mappa letöltésére is érvényes.
- **Frissítések ellenőrzése** és **Update cím** – alapból kikapcsolva. Bekapcsolva induláskor és a beállítások mentése után a program a GitHub API-n keresztül keresi a legnagyobb stabil verziószámot. Az alapértelmezett cím https://github.com/szbaalint/itsMyMusic/releases. Újabb verzió esetén a Beállítások melletti felfelé mutató nyílra kattintva a kiadások oldala nyílik meg az alapértelmezett böngészőben. A letöltés és a telepítés kézi.
- **Home mappa** – alapból `%APPDATA%\itsMyMusic`. A program a kiválasztott mappába menti a `settings.json` fájlt és átmásolja a legutóbbi gyűjtemény útvonalát, a mappajelöléseket és a lejátszási listákat. A régi példányok megmaradnak. Az alapértelmezett helyen lévő `home.txt` alapján mindkét kiadás megtalálja az aktív mappát.

### Naplózás

A program induláskor az EXE mellett létrehozza a `logs` mappát, ha a könyvtár írható. Az `info.log` a műveleteket, a címkementés fájlonkénti lépéseit és a futásidőket, az `error.log` a hibákat tartalmazza. A naplók újraindításkor folytatódnak, és tartalmazhatnak teljes elérési utakat. Megosztás előtt ellenőrizd a tartalmukat.

### Optimalizáció

A mappalistában és a bal oldali fában az üres kör jelzi a még nem optimalizált mappát. A körre kattintva zöld pipát tehetsz a mappához, a pipára kattintva törölheted a jelölést. A jelölés önmagában nem indít rendezést. Áthelyezéskor a célmappa és a gyűjteményen belüli hozzá tartozó legfelső mappa (általában az előadó) is pipát kap. A jelölések az adott számítógépen, felhasználónként, útvonal alapján maradnak meg a Home mappa `optimized-folders.json` fájljában.

A jobb szélen lévő **Optimalizáció** gombbal indíthatod a varázslót. A jobb felső × bármelyik lépésben bezárja és elveti az előnézetet.

1. **Mappák kiválasztása** – a kijelölt mappák közvetlen fájljai szerepelnek az elemzésben. Az almappákat külön jelöld ki. A **Fájlok áttekintése** gombbal ellenőrizheted a listát. A **Következő** indítja a címkék elemzését.
2. **Címkék javítása** – a **Módosítás és tovább** menti a javasolt értékeket, majd megnyitja az újrarendezést. Az **Átugrás** mentés nélkül lép tovább. Ha nincs menthető javaslat, a **Tovább** gomb nyitja meg a következő lépést.
3. **Mappák újrarendezése** – a program újraolvassa a kiválasztott fájlok tényleges címkéit. Az **Átugrás** bezárja a varázslót áthelyezés nélkül. A **Vissza** gomb újraolvassa a címkéket és visszavisz a második lépésre. A már elmentett címkék megmaradnak.

Ha van csak felhőben lévő fájl, az elemzés előtt választhatsz a letöltés és a kihagyás között. A párhuzamos letöltések száma a Beállításokban módosítható. A jóváhagyott letöltés adatforgalommal jár, a helyi példány a későbbi lépések átugrásakor is megmaradhat.

#### Címkék javítása

Az oszlopfejléc visszavonó gombja a teljes kijelölésben visszaállítja az adott mezőt a fájlokból beolvasott értékre. Ez a kézi módosításokat és az automatikus javaslatokat is elveti. A többi oszlop változatlan marad.

A **Mappák újrarendezése** lépésben a **Gyűjtőmappa** és a főmappa nevének módosításakor automatikusan frissül az előnézet. A beállítás a korábban mentett címkéket nem módosítja. Gyűjtőmódban alapértelmezés szerint a szám előadója alapján rendez, akkor is, ha már van albumcímke. Üres főmappával például `Előadó\Előadó - Cím.mp3`, a **Kislemezek** főmappával `Kislemezek\Előadó\Előadó - Cím.mp3` lesz a cél a katalógus gyökeréhez képest. A főmappa egyetlen mappanév lehet. Az új mappákat a program csak az áthelyezés elfogadásakor hozza létre.

A **Csoportosítás előadó szerint** és a **Csoportosítás album szerint** egymástól függetlenül kapcsolható. Normál rendezésnél mindkettő aktív, gyűjtőmódban az album szerinti rendezés alapból ki van kapcsolva. A kézi albumbeállítás módváltáskor megmarad. Ha az album szerinti csoportosítás aktív, az albumcím nélküli számok az `Unknown Album` mappába kerülnek. A mappanév nem kerül be az albumcímkébe. Mindkét csoportosítást kikapcsolva a fájlok a választott főmappába vagy a katalógus gyökerébe kerülnek.

Ha a hangnem Camelot-kódra váltható és van érvényes BPM, a fájlnév mindkettővel kiegészül, például `[10A] [135BPM] 02. Előadó - Cím.flac`. Ha valamelyik hiányzik, a fájlnév előtag nélkül készül.

A mappák és a lejátszási listák első oszlopa a **Kulcs**. Mellette a **BPM** a fájlban tárolt tempót mutatja. Hiányzó értéknél üres marad. A felismert hangnem Camelot-formátumban jelenik meg (például `Gm`, `G minor` vagy `11m` esetén `6A`). Az ismeretlen érték változatlanul látszik, a hiányzó adat üres marad. Az átváltás csak a megjelenítést érinti, a címkeszerkesztőben és az eredeti címkék között a fájlban tárolt érték érhető el. MP3 és FLAC fájloknál az elemző a hiányzó kulcshoz a fájlnévben önállóan szereplő Camelot-kódot javasolja (`1A`–`12A`, `1B`–`12B`). Az `Artist - Track [10A].flac` esetén a javasolt cím `Track`, a kulcs `10A`. A **Módosítás és tovább** menti az elfogadott értéket.

Az elemzés után a táblázat a fájlból olvasott értékeket és a javasolt javításokat mutatja. Ha a cím az előadó nevével és kötőjellel kezdődik, a program javasolja az ismétlődő előadó eltávolítását. Az új fájlnévben a címkejavítás átugrásakor is csak egyszer szerepel az előadó. Minden javaslat alatt szerepel a forrása. A gondolatjel azt jelenti, hogy az adott mezőhöz nincs adat. A nem támogatott és kihagyott fájloknál a fájlnév alatt látható az ok.

Például a `Pythius - Abandon [BLCKTNL012] (2014)\01. Pythius - Air Raid.flac` útvonalból a program felismerheti a sorszámot, az előadót, a címet, az albumelőadót, az albumot, a katalógusszámot és az évet. A `(2009) Super8 & Tab - Irufushi (Anjunabeats [ANJ139D])` mappából az album címe `Irufushi`, a katalógusszám `ANJ139D`. A **Kihagyott fájlok elrejtése** jelölőnégyzet csak a menthető javaslattal rendelkező sorokat mutatja. A szűrés nem változtatja meg a mentés körét.

A becslés tévedhet, ezért mentés előtt ellenőrizd a kiemelt értékeket. A **Módosítás és tovább** az összes menthető javaslatot beírja a zenefájlok címkéibe. A fájlnevek és az útvonalak változatlanok maradnak. A **Vissza** és az × mentés nélkül hagyja el az előnézetet.

A táblázat mappánként váltakozó színnel csoportosítja a fájlokat. A mappanév alatt látszik a fájlnév, a mappanév fölé húzva az egeret a teljes útvonal is olvasható. Az Egyebek oszlop a formátumot és a fájlméretet mutatja.

A táblázatban dupla kattintással szerkesztheted a sorszámot, előadót, címet, albumelőadót, albumot, évet, katalógusszámot és zenei kulcsot. Az **Enter** vagy a cellából való kikattintás frissíti az előnézetet, az **Esc** elveti az aktuális bevitelt. A cella visszavonás gombja a fájl eredeti értékét állítja vissza kézi módosítás és automatikus javaslat esetén is. A korábban üres mezőből a javaslat törölhető, de meglévő címkét nem lehet üresre írni.

A program közvetlenül a fájlokban módosítja a címkéket, egyszerre legfeljebb két fájlban. Ellenőrzi a fájlokat írás előtt, majd visszaolvassa az eredményt. **Nem készül biztonsági másolat**, így megszakítás vagy íráshiba esetén a fájl sérülhet, az eredeti állapot nem áll automatikusan vissza. Hibánál a többi fájl feldolgozása folytatódik, és a végén látható, mely fájlokat nem sikerült menteni. A már mentett módosítások nem vonhatók vissza az alkalmazásban.

A grafikus kiadás a [go-taglib](https://github.com/sentriz/go-taglib) v0.10.4 könyvtárat használja a beágyazott TagLib 2.1.1 és a [wazero](https://github.com/tetratelabs/wazero) futtatókörnyezet segítségével. A licencek a [licenses](licenses/) mappában találhatók.

#### Mappák újrarendezése

A harmadik lépésben ellenőrizd a tervezett mappafát és az eredeti útvonalakat. A **Változatlanul marad** listán látható a kihagyás oka. Az **Átugrás** elveti a rendezési tervet. Csak az **Elfogadás és áthelyezés** hoz létre mappákat és mozgatja át az előnézetben felsorolt fájlokat.

A cél a megnyitott gyűjtemény gyökeréhez viszonyított `Albumelőadó\[Katalógusszám] Album (Év)\01. Előadó - Cím.kiterjesztés`. Ha nincs külön felismerhető albumelőadó, a címkejavítás a szám előadóját javasolja albumelőadónak. Hiányzó album esetén az alapértelmezett cél például `Zyce\Unknown Album\Zyce - Spirits.mp3`. Év nélkül az albummappa nevéből elmarad az év és a zárójel, például `Pythius\[BLCKTNL012] Abandon\01. Pythius - Air Raid.flac`. Sorszám nélkül a fájlnév `Előadó - Cím.kiterjesztés`. A katalógusszám körül egy pár szögletes zárójel szerepel akkor is, ha a címke már tartalmazza. Katalógusszám nélkül a szögletes zárójel is elmarad. A tiltott karakterek helyére teljes szélességű megfelelőjük kerül, például `Re：Transmissions`.

A nem támogatott fájlokat (például borítót, PDF-et vagy szövegfájlt) a program az eredeti nevükön helyezi át a forrásmappából az azonosított célmappába. Ha több cél is szóba jön, az előnézetben forrásmappánként kiválaszthatod a kísérőfájlok célmappáját. Egyértelmű vagy kiválasztott cél hiányában a kísérőfájlok a helyükön maradnak.

Az előadó vagy számcím nélküli zenék, az ütköző, továbbra is csak felhőben lévő és ismeretlen elérhetőségű fájlok a helyükön maradnak. A címkék és a fájlok tartalma nem változik. A program nem ír felül meglévő fájlt. Az áthelyezések után törli a kiürült forrásmappákat, ha azokból ténylegesen mozgatott fájlt. A gyűjtemény gyökere, valamint a rejtett fájlt vagy almappát tartalmazó könyvtárak megmaradnak. Elfogadáskor a teljes tervet újra ellenőrzi. Ha mozgatás közben hiba történik, a művelet leáll, a már áthelyezett fájlok az új helyükön maradnak. A program jelzi a darabszámot és a hibát, majd újraolvassa a gyűjteményt. Sikeres áthelyezés után az első új albummappa nyílik meg. Ha minden célmappa létezett már, az első áthelyezett fájl mappája nyílik meg.

### Böngészés és részletek

- A fájllistában **Ctrl + kattintással** mappákat adhatsz a kijelöléshez vagy vehetsz ki belőle. Jobb kattintással a kijelölt mappák egyikén a teljes csoportra érvényes menü nyílik meg. Ilyenkor a két megnyitási lehetőség inaktív, az **Optimalizálás** az összes kijelölt mappát bejelöli a varázslóban. Egy másik mappán jobb kattintva csak arra a mappára érvényes a menü.
- Jobb kattintásra a mappafában, a fájllistában és a felső útvonalon megjelenik a mappa helyi menüje. A **Megnyitás** az alkalmazásban, a **Megnyitás Böngészőben** a Windows Fájlkezelőben nyitja meg a mappát. Az **Optimalizálás** újraindítja a varázslót a választott mappával.
- A **Törlés** a teljes kijelölésre vonatkozik. Ha minden mappa üres, a törlés azonnali. Ha van köztük nem üres, egyetlen megerősítés szükséges a teljes csoport végleges törléséhez. Elutasításkor minden mappa megmarad. A gyűjtemény gyökérmappája védett.

- Az **S** a keresőbe lép. A kereső minden beírt szót megkeres ugyanannak az elemnek a nevében vagy már beolvasott címkéiben, tetszőleges sorrendben. A `hedflux loud` keresés például megtalálja a `01. Hedflux - Music Is My Weapon (Far Too Loud Remix).mp3` fájlt. A találatok gépelés közben frissülnek. A **Tab** vált a megnyitott fülek között. Az Enter mappatalálatnál megnyitja a mappát, fájltalálatnál a fájl mappájába ugrik.
- A **Részletek** fül a fájl jobb gombos menüjéből vagy a varázsló áttekintő listájában dupla kattintással nyitható meg. Új fájl megnyitása lecseréli az adatlapot. Az Esc vagy az × bezárja. A csak felhőben lévő fájl teljes tartalmát beolvassa, ami adatforgalommal jár. A szolgáltató kezeli a helyi példány tárolását.
- Az adatlapon a fájladatok mellett a támogatott formátumok olvasható címkéi, az eredeti mezőnevek, az MP3 első MPEG-hangkeretének és a FLAC STREAMINFO blokkjának adatai jelennek meg. A beágyazott borító a fejlécben látható. A **Mappa megnyitása** gomb a fájl mappáját nyitja meg a Windows Fájlkezelőben. A Részletek fülön a fájlnév másik nézetre váltás után is látható.
- A Találatok fül Mappa oszlopa a teljes befoglaló mappát mutatja, például `D:\Zene\Jazz\Album`. Hosszú útvonalnál vidd az egeret a cellára, vagy szélesítsd ki az oszlopot.
- Az Állapot oszlop a Windows által jelzett elérhetőséget mutatja. A mappák állapota az almappák fájljait is összesíti. A **Részben letöltve** helyi és felhős fájlok vegyes jelenlétét jelzi. Az üres mappáknál a Windows mappaattribútumai számítanak. A Letöltve állapotú zenefájlok részleteit a program az aktuális mappában vagy a keresés találatai között automatikusan beolvassa. A Csak a felhőben állapot a hiányosan letöltött fájlokat is magában foglalja. Az Ismeretlen állapotú és a felhőben lévő fájloknál csak kézzel kérhető a beolvasás. Külső változtatások után a könyvtár frissítésével újra lekérheted az állapotot. A szolgáltató által helyi fájlként feltüntetett távoli fájloknál a Windows jelzései félrevezetők lehetnek.
- A **Letöltés** (**I**) a kijelölt zenefájl, az **Összes letöltése** (**Shift+I**) az aktuális mappa támogatott zenefájljainak letöltését és címkeolvasását indítja el. A Leállítás megvárja a folyamatban lévő fájlokat, újabb letöltést nem indít. A frissítés újraolvassa a katalógust, és törli a memóriában tárolt címkéket.
- A **Címkék** gomb (**M**) kapcsolja a zenei oszlopokat. A billentyűzet ikon megmutatja a többi gyorsbillentyűt.

### A grafikus változat fordítása Windows x64 gépen

Go 1.24 és Node.js 20.19 vagy újabb verzióval a projekt gyökeréből futtasd az alábbi parancsokat.

```powershell
npm --prefix frontend ci
npm --prefix frontend run build
go build -buildvcs=false -tags "gui,desktop,production" -trimpath -ldflags="-s -w -H windowsgui" -o itsMyMusic.exe .
```

## Konzolos kiadás

Az itsMyMusic-Console.exe önálló konzolos program 64 bites (x64) Windows 10 és 11 rendszerhez. Első indításkor a meghajtók listája jelenik meg. A program a legutóbb sikeresen beolvasott gyökérmappa útvonalát a Home mappa `last-folder.txt` fájljában tárolja. Következő indításkor az Enter megnyitja ezt a mappát, az Esc a meghajtóválasztóra lép. A parancssorban megadott útvonal elsőbbséget élvez.

Mindkét listában a Page Up és a Page Down egy képernyőnyi elemmel mozgatja a kijelölést.

## Zenekönyvtár kiválasztása

- A ↑ és ↓ nyilakkal jelölj ki egy meghajtót vagy almappát.
- Az Enter vagy → megnyitja a kijelölt elemet. A böngésző csak az almappákat mutatja.
- A ← vagy Backspace visszalép egy szintet. A D frissíti és megnyitja a meghajtók listáját.
- Az Y a felül látható, éppen megnyitott mappát választja ki, és elindítja a teljes beolvasást.
- Az Esc kilép a programból.

Ha a konzol nem támogatja a választót, az útvonal begépelhető. PowerShellből is indítható például így.

```powershell
.\itsMyMusic-Console.exe "D:\Saját zene"
```

## Keresés a katalógusban

- Nyomd meg az **S** billentyűt, írj be egy névrészletet, majd nyomj Entert. A Backspace törli az utolsó karaktert, az Esc megszakítja a bevitelt.
- A keresés a kiválasztott gyökérmappa és az összes almappa fájl- és mappaneveiben keres, a kiterjesztést és az ismert zenei címkéket is beleértve. Minden szónak ugyanahhoz az elemhez kell illeszkednie, tetszőleges sorrendben. A kis- és nagybetűk azonosnak számítanak. A keresés csak a memóriában lévő listát használja.
- A **Tab** vált a Mappák és a Találatok fül között. Az aktív fület türkiz háttér és szögletes zárójel jelöli. Mindkét fül megőrzi a kijelölést.
- A találatok táblázatában a fájladatok és a már betöltött zenei címkék mellett a Mappa oszlop a gyökérhez viszonyított útvonalat mutatja. A pont a gyökérmappát jelöli. 130 karakter alatt az M billentyűvel válthatsz a két oszlopcsoport között.
- A találatok között a nyilakkal és a Page Up / Page Down billentyűkkel mozoghatsz. Az **Enter** megnyitja a kiválasztott mappát, fájl esetén a fájl mappájába ugrik és kijelöli a fájlt. Innen az I billentyűvel kérheted a címkéket.

## Beolvasás és böngészés

A program az egész mappafát beolvassa a memóriába. A táblázat oszlopai a típus (T), a teljes fájl- vagy mappanév, a fájlméret, a helyi módosítási idő és a kiterjesztés. A méret két tizedesjeggyel jelenik meg, 1024 KB alatt KB-ban, attól kezdve MB-ban (1 KB = 1024 bájt). A mappáknál a méret és a kiterjesztés üres. A hosszú neveket a program a képernyőn rövidíti. A mappák bejárása és a nézetváltás során a program nem olvassa a zenefájlok tartalmát.

### Zenei címkék kézi betöltése

Jelölj ki egy zenefájlt, majd nyomd meg az **I** billentyűt. A program csak ezt a fájlt nyitja meg a címkék beolvasásához. Ez a felhőből akár a teljes fájl letöltését is elindíthatja. A címkék a mappafa újraolvasásáig vagy kilépésig maradnak a memóriában. Az Artist, Title, Album, Length és Release year oszlopokban a hiányzó adatok üresen maradnak. A **Shift+I** az aktuális mappa összes támogatott zenefájlját megnyitja, a rejtett fájlsorokat is beleértve. Ez az összes érintett fájl felhőből történő letöltését elindíthatja. Az almappákat kihagyja. A végén megjelenik a címkével, illetve játékidővel rendelkező fájlok és a hibák száma.

A Length oszlop perc:másodperc formában mutatja a TLEN (ID3v2.3/2.4) vagy TLE (ID3v2.2) ezredmásodperces értékét. Ezek hiányában az alkalmazás az egyéni DURATION és LENGTH címkékből is elfogadja a perc:másodperc vagy óra:perc:másodperc alakú értékeket. FLAC-fájloknál időcímke hiányában a STREAMINFO fejlécben tárolt mintaszámból és mintavételi frekvenciából határozza meg a játékidőt, a hanganyag dekódolása nélkül. MPEG-1 Layer III MP3 esetén a program először a Xing, Info vagy VBRI fejléc keretszámát keresi. Ennek hiányában az első négy azonos bitrátájú keret alapján, a fájlméretből becsli a hosszt az ID3 adatok levonásával. Változó bitráta esetén ez pontatlan lehet. Ha egyik forrás sem használható, a cella üres marad. A kiadási év hiányában a felvétel évét használja, ha ismert.

Az **M** mindkét fülön megjeleníti vagy elrejti a zenei oszlopokat. A kézi beállítás a katalógus bezárásáig megmarad. Az első kapcsolásig a betöltött címkék automatikusan megjelennek. Legalább 130 karakter széles ablakban a zenei adatok a fájladatok mellett jelennek meg, keskenyebb ablakban a helyükön.

A címkeolvasó a [dhowden/tag](https://github.com/dhowden/tag) könyvtárat használja ([licenc](LICENSE-tag.txt)). A fájlokat érintetlenül hagyja. A bejárás során a szimbolikus linkeket kihagyja, a hozzáférési hibákat jelzi.

A kiválasztott mappában először a közvetlen almappák (türkiz, D jelölés), majd a fájlok (világosszürke, üres oszlop) látszanak, csoportonként névsorrendben. A lista a konzol méretéhez igazodik, és a kijelöléssel együtt gördül.

- ↑ és ↓ mozgatja a kijelölést. Enter vagy → megnyitja a mappát.
- ← vagy Backspace visszalép az előző kijelöléshez. A gyökérből a D billentyűvel választhatsz másik meghajtót.
- F megjeleníti vagy elrejti az aktuális mappa fájljait.
- Esc kilép.

### Szöveges tartalék mód

Ha a konzol nem támogatja a nyílbillentyűs böngészést, a következő parancsok használhatók.

| Parancs | Művelet |
| --- | --- |
| Sorszám | Közvetlen almappa megnyitása vagy fájl útvonalának és adatainak megjelenítése |
| .. | Egy szinttel fel a gyökérig |
| / | Vissza a gyökérbe |
| fa | Az aktuális mappa teljes fája |
| lista | Az aktuális szint számozott listája |
| új vagy uj | Mappaválasztó megnyitása |
| q | Kilépés |

## Fordítás Windows x64 rendszeren Go 1.24 használatával

```powershell
go test -buildvcs=false ./...
go build -buildvcs=false -trimpath -ldflags="-s -w" -o itsMyMusic-Console.exe .
```

## Automatikus Windows-kiadások

A verziót a gyökérben lévő [manifest.MF](manifest.MF) adja meg `version=0.1.1` formában. A verzió emeléséhez ezt a fájlt módosítsd. A fordító mindkét EXE-be beágyazza a verziót, amelyet az ablak címsorában vagy az `itsMyMusic-Console.exe --version` paranccsal ellenőrizhetsz.

A GitHub Actions a `main` ágra küldött commitokhoz külön kiadásokat készít. Az első feltöltéskor az ág aktuális állapotát fordítja le. Később több commit együttes feltöltésekor a főág első szülő szerinti történetét követi, így egy merge egy kiadást eredményez. A címke a verziót és a commit rövid azonosítóját tartalmazza. A ZIP neve például `itsMyMusic-0.1.1.zip`. A két önálló EXE közül elég a használni kívántat kicsomagolni.
