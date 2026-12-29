# romana v2

Serviciu MCP pentru texte în română, gândit pentru modele mici. Nu are skill și nu are AI în el: primește un text și întoarce un raport scurt, din dicționar.

Stadiu: experimental (`2.0.0-proba`). Rulează local; nu face parte din binarele publicate și nici din serverul public `mcp.doitmagic.ro`. Este un modul Go separat, deci comenzile de mai jos se rulează din `v2/`.

Are o singură unealtă, `verifica_text`, care face toate analizele la un loc:

- cuvinte care nu sunt în dicționar (`necunoscut`: pot fi greșite sau doar absente de acolo);
- scrieri diferite de DOOM 3 (`scriere`);
- forme nerecomandate și plurale pe care DOOM 3 nu le dă (`forma`);
- acordul între cuvinte vecine (`acord`): „o medic”, „femeie gravida”, „copiii merge”.

`recomandat` apare numai când forma bună e sigură. Un cuvânt necunoscut care diferă de unul din dicționar doar prin diacritice primește `cu_alte_diacritice`: posibilități, nu forme sigure.

Pe lângă semnale, raportul are formele corecte care nu trebuie schimbate, perechile de ales după sens, cuvintele care lipsesc din DOOM 3, necunoscutele care pot fi nume și definițiile cuvintelor semnalate. La un cuvânt necunoscut pot veni și cel mult opt `apropiate`: cuvinte din dicționar care seamănă la scriere, întâi cele mai puțin diferite și, între ele, cele mai des folosite. Cu `forme_ale_bazei: true` vin lângă ele și `forme_ale_bazei`: pentru cel mult două cuvinte de bază găsite, formele lor cele mai apropiate de ce s-a scris, fiecare cu ce formă este. Sunt ghicite, nu se pun niciodată singure în text și se caută doar pentru primele 15 cuvinte necunoscute dintr-un text. Prescurtările („nr.”, „dvs.”), derivatele cu „ne-” și „re-” ale unor cuvinte din dicționar și numele de fișiere nu se semnalează. Cu `explica` se cer definițiile oricărui cuvânt, cel mult 20 într-o cerere. Cu `corecteaza: true` raportul are și `text_corectat`: textul cu formele sigure deja puse. O formă e sigură când semnalul are o singură formă recomandată, nu ține de sensul frazei și nu se calcă cu alt semnal; semnalele rezolvate așa au `aplicat: true`, iar pozițiile rămân cele din textul trimis.

Regulile sunt generale: nu există liste de cuvinte și nici sugestii ghicite. Unde dicționarul lasă o citire bună, serviciul tace.

## Baza

Baza nu stă în repo și nu se distribuie. Se construiește local, din copia SQLite a exportului oficial dexonline și din articolele DOOM 3:

```
go run ./cmd/romana-v2 baza -dex <dexonline.sqlite> -doom3 <doom3.sqlite> -iesire <v2.sqlite>
```

Rămân formele, cuvintele de bază, definițiile, sensurile și articolele DOOM 3 întregi. Subtitrările, indexul de căutare în text și datele site-ului nu se copiază.

## Folosire

```
go run ./cmd/romana-v2 serviciu -asculta 127.0.0.1:18751
go run ./cmd/romana-v2 verifica < text.txt
go run ./cmd/romana-v2 masoara <folder cu .md sau .txt>
```

Serviciul răspunde la `POST /mcp` (JSON-RPC, fără sesiune) și la `GET /sanatate`. Răspunde numai pe adresele din `-asculta` și pe numele din `-gazde`; cererile venite din pagini web străine sunt refuzate. Textele primite nu se salvează și nu apar în jurnal.

Limite: 20.000 de caractere pe text. Pozițiile din raport sunt în caractere Unicode, de la 0. Codul, adresele și etichetele din Markdown se sar.

## Structura

- `cmd/romana-v2`: comanda.
- `internal/baza`: construirea și citirea bazei.
- `internal/verifica`: analizele.
- `internal/mcp`: marginea HTTP.

## Teste

```
go test ./...
go test ./internal/verifica -fuzz FuzzPozitii -fuzztime 20s
```

Testele din `internal/verifica` cer baza construită (`ROMANA_V2_BAZA` sau locul obișnuit); fără ea se sar.
