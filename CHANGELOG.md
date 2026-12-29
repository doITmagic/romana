# Jurnal de modificări

## Neversionat

- **Unealta nouă `analizeaza_grafia`** pe serverul public, când sunt configurate ambele indexuri. Dă indicii de ortografie și tipografie, cu poziții, surse și regula potrivită: grafii separate, legate sau cu cratimă atestate în dicționare, semne fără spațiu după ele, delimitatori fără pereche, ghilimele mixte, cuvinte absente din indexuri și grafii diferite în același document. Nu corectează textul; agentul decide în context.
- **Formele corecte nu mai primesc fișă degeaba.** `verifica_text` și `analizeaza_grafia` (serverul public) semnalau „îmi”, „își”, „îți” și alte câteva mii de forme bune, pentru că luau numărul de ordine al formei din paradigma dexonline drept semn de variantă. Acum contează numai dacă dexonline recomandă forma. La fel și câmpul `varianta` din `cauta_cuvant`.
- `trimite_feedback` primește și numele `analizeaza_grafia`, iar apelurile ei intră în statistici, doar cu starea (reușit sau eroare), fără text și fără termenii ceruți.
- **Baza locală are versiunea în nume:** `~/.local/share/romana/dex-4.sqlite`, iar starea actualizării stă lângă ea. Două versiuni de `romana` pe același calculator nu-și mai refac una alteia baza și nu mai descarcă exportul de fiecare dată. Fișierul vechi, `dex.sqlite`, rămâne pe loc și poate fi șters dacă nu-l mai folosește alt program. Căile date prin `--db` și `ROMANA_DEX` merg ca înainte.
- CI-ul rulează și testele modulului `v2/`.
- README: ghid pentru agenții AI, cu fiecare unealtă MCP, cereri, răspunsuri reale și felul în care se citesc.
- **Romana v2, experimental** (`v2/`, modul Go separat): un serviciu MCP pentru modele mici, cu o singură unealtă, `verifica_text`, care face toate analizele într-un apel: cuvinte necunoscute, scrieri și forme diferite de DOOM 3 și acordul între cuvinte vecine. Nu intră în binarele publicate și nici în serverul public.
- **Textul corectat, fără numărătoare.** `verifica_greseli` (serverul public) și `verifica_text` (serverul local) întorc `text_corectat`: textul primit, cu toate greșelile sigure corectate, chiar și când lista observațiilor e tăiată la 200. Clientul nu mai are de calculat poziții, care diferă de la un limbaj la altul (octeți în Go, caractere în Python, UTF-16 în JavaScript). Fiecare observație are în plus `linie` și `context` (fragmentul cu cel mult două cuvinte de o parte și de alta), pentru căutare și înlocuire; `inceput` și `sfarsit` rămân, în octeți, pentru clienții existenți. Pachetul `lint` are `VerificaSiCorecteaza`, `Corecteaza` și `Aplica`.
- **Limitele, la vedere.** Descrierile uneltelor și instrucțiunile serverului public încep cu limitele (200.000 de caractere pe apel, 200 de observații, 2.000 de apeluri și 600 de reguli diferite pe zi de la aceeași adresă IP, ziua în UTC), iar schemele de intrare au `maxLength`. Pagina de start are o secțiune „Limite”, iar textul simplu de la `/` le spune pe scurt.
- **Pagina de start, refăcută** în stilul site-ului doitmagic.ro: carduri pentru unelte, limite și instalare, limitele principale sub adresa serverului și o variantă în engleză completă, cu aceleași secțiuni.
- **Statistici:** evenimentul `tools/list` și proprietatea `tip` (`robot` pentru cataloagele MCP, `client` în rest).
- **Pagina de start a serverului public** (`https://mcp.doitmagic.ro/`): HTML mic, încorporat în binar, doar cu CSS inline, în română și, pe scurt, în engleză. Are adresa MCP, pașii pentru claude.ai, Claude Code, Codex și ChatGPT, „Un proiect DO IT MAGIC SOFTWARE” cu legătură spre doitmagic.ro și legături spre articol, GitHub, directorul Claude, confidențialitate și condiții. Doar această rută are o politică CSP mai largă (`style-src 'unsafe-inline'; img-src 'self'`); restul rutelor, `/mcp` inclus, păstrează politica strictă. Clienții care cer `text/plain` sau `application/json` primesc, ca înainte, textul simplu, acum cu legătura spre doitmagic.ro.
- `/icon.png` și `/favicon.ico` servesc pictograma proiectului, în 256 × 256 (directorul Claude folosește favicon-ul serverului când nu are pictogramă), iar `/.well-known/security.txt` (RFC 9116) dă contactul pentru raportarea vulnerabilităților.
- Pagina de start și manifestele pluginului descriu `verifica_greseli` ca în descrierea uneltei: „greșelile sigure, cele care nu depind de context”. `TestSecurityTxtExpira` pică cu 30 de zile înainte de data din `Expires`, ca fișierul security.txt să fie reînnoit la timp.
- `PRIVACY.md` și `TERMS.md` sunt publicate și pe doitmagic.ro, iar manifestele de plugin trimit la paginile acelea, în engleză.

## 0.3.1 (2026-10-23)

- `romana verifica --sigure [fișiere…]`: doar greșelile sigure, fără dicționar și fără rețea, pe mai multe fișiere, cu rândul și coloana; fișierele care nu par în română se sar. Cu `--github`, ca adnotări GitHub Actions.
- Acțiunea GitHub (`action.yml`, `uses: doITmagic/romana@v0`): verifică textele în română din pull request-uri și pune adnotări pe rânduri; `fail: true` oprește jobul.
- Pluginul pentru Claude (`.mcp.json`) aduce și serverul public, `romana-public`: în claude.ai, unde serverul local nu rulează, instalarea pluginului dă și uneltele `verifica_greseli` și `cauta_regula`.
- README: GIF-ul demonstrației (serverul public apelat din Codex), configurarea pentru GitHub Copilot (VS Code și agentul de pe github.com), secțiunea „GitHub Action”.

## 0.3.0 (2026-10-23)

- **Server MCP public**, la `https://mcp.doitmagic.ro/mcp` (Streamable HTTP), gratuit și doar de citire, cu două unelte care nu cer dicționarul: `verifica_greseli` (greșelile sigure din pachetul `lint`) și `cauta_regula` (cele 854 de reguli ale skillului, după ID sau după cuvinte). Dicționarul dexonline nu ajunge pe server, pentru că licența nu permite redistribuirea lui.
- Comanda nouă `cmd/romana-public` (Echo v5: limite pe adresă și pe cereri simultane, mărimea corpului, timpi, antete de securitate; nicio linie de jurnal despre cereri) și `deploy/mcp/` (Docker, distroless, în spatele nginx-proxy). `ACCES=chatgpt` restrânge serverul la adresele ChatGPT.
- Pachetul `reguli` citește regulile din fișierele de referință, incluse în binar.
- `lint` rămâne liniar pe texte construite cu intenție: potrivirile de pe un rând, ghilimelele fără închidere, etichetele deschise, zonele ignorate (căutare binară) și spațiile duble nu mai costă pătratic; `lint.VerificaMax` nu ține în memorie mai multe observații decât întoarce. Un text de 200.000 de caractere se verifică acum în cel mult o secundă, nu în minute.
- Serverul public: cel mult 8 cereri simultane, interogări de cel mult 200 de caractere, cotă zilnică pe adresă (2.000 de apeluri, 600 de reguli diferite; adresele ChatGPT sunt scutite), statistici de folosire în Umami (fără texte și fără IP), `GOMEMLIMIT` și fără swap în container.
- `mcp.json` (pentru Codex și ChatGPT) indică serverul public; `romana-plugin.zip` îl conține. În `plugin.json`: cazurile de test cerute de OpenAI pentru verificarea serverului.
- `PRIVACY.md` și `TERMS.md` descriu serverul public: ce primește (textul de verificat), că nu păstrează nimic și ce ține jurnalul proxy-ului web.

## 0.2.4 (2026-10-23)

- `TERMS.md`, condițiile de folosire (licența MIT, fără garanție, fără serviciu și fără cont), cu legătura în ambele manifeste; catalogul OpenAI o cere.
- Descrierea pentru catalogul OpenAI nu mai numește alte aplicații de AI, iar categoria e „Communication”.
- `romana-plugin.zip` conține și `TERMS.md`.

## 0.2.3 (2026-10-23)

- Pictograma nouă, pentru cataloage: marca „romana” de pe banner, pe care un corector o face de mână „română”, cu „^”, cu căciula și cu nota „corectă” deasupra. Sursa HTML e alături de imagine.

## 0.2.2 (2026-10-23)

- Pregătit pentru cataloagele oficiale (directorul Claude și catalogul de pluginuri OpenAI): pictograma pluginului, `PRIVACY.md` și datele listării OpenAI în `plugin.json` (`extensions.com.openai`), cu descrierea și în română.
- `romana-plugin.zip` conține și pictograma, și `PRIVACY.md`.
- Bannerul din README e în sintaxă Markdown, iar brieful lui nu mai numește imaginea în cod; validatorul directorului Claude le semnala pe amândouă.

## 0.2.1 (2026-10-23)

- **Skillul pornește singur și în claude.ai.** Descrierea spune acum explicit să fie folosit la orice cerere de scris, corectat, verificat sau tradus în română, oricât de scurtă. Într-o conversație nouă din claude.ai, la o corectură scurtă, skillul nu pornea, iar modelul „corecta” forme corecte („unul din”, „prețuri scumpe”, „click”). Testele de pornire, pe Claude: 22 din 22 la cazurile în care trebuie să pornească, 0 din 22 la cele în care nu.
- **Instalarea direct din GitHub, fără clonare:** `claude plugin marketplace add doITmagic/romana` și `codex plugin marketplace add doITmagic/romana`. În claude.ai, prin „Add marketplace” → `doITmagic/romana`; în ChatGPT, prin arhiva `romana-plugin.zip`.
- **Release-ul are și `romana-plugin.zip`**, cu skillul, fără serverul MCP și hook-ul, pentru aplicațiile care încarcă un plugin ca arhivă.

## 0.2.0 (2026-10-23)

A doua fază: unealta de dicționar. Skillul și binarul merg și împreună, și separat.

### Binarul `romana`

- **Comenzile:**
  - `cauta <cuvânt>`: de la orice formă flexionată la leme, cu partea de vorbire, formele cu etichetă, dicționarele care atestă cuvântul și definițiile pe care licența le permite;
  - `verifica [fișier]`: cuvintele care nu sunt în dicționar și greșelile sigure;
  - `mcp`: server MCP pe stdio, cu `cauta_cuvant` și `verifica_text`;
  - `import [fișier]` și `update`: baza;
  - `verifica --hook`: pentru hook-ul PostToolUse din Claude Code.

  Toate au `--json` și `--offline`.
- **Datele** vin din exportul oficial dexonline (GPL v2+). Exportul și baza nu se distribuie: fiecare utilizator își construiește baza local, într-un minut.
  - La prima folosire, binarul descarcă singur exportul (~360 MB).
  - Verifică actualizări cel mult o dată pe săptămână, cu cerere condiționată, într-un proces separat. După o descărcare eșuată face o pauză de o oră, iar `romana import` o pornește imediat.
  - Afișează doar definițiile surselor care permit asta (DEX ’98, DEX ’96). Celelalte apar doar ca nume, în lista de surse.
- **DOOM 3:** câmpul `doom3` spune dacă dicționarul ortografic al Academiei atestă lema. E un indiciu, nu o dovadă.
  - Când DOOM 3 nu atestă o lemă, dar definiția ei trimite la una atestată („DEGIVRA vb. I v. dejivra.”), `nota` spune ce se recomandă.
  - Dacă forma e atestată ca alt cuvânt (un omonim), nota cere judecata după sens.
- **Greșelile sigure** (linterul):
  - ș și ț cu sedilă (RO-TIP-027);
  - grafia veche cu „î” în interior și „sînt” (RO-TIP-128);
  - „vroiam” (RO-GRA-067);
  - spațiile înaintea punctuației și spațiul dublu.

  Nu se ating:
  - codul, URL-urile, HTML-ul și front matter-ul;
  - formulele și tabelele;
  - citatele;
  - numele proprii, cuvintele străine și compusele cu prefixoide („videoînregistrare”).
- **Un text scris complet fără diacritice** primește o singură notă (`fara_diacritice`), nu câte o observație pentru fiecare cuvânt.
- **`verifica_text`** spune în fiecare răspuns ce nu verifică: acordul, sensul, coerența, punctuația și stilul. Un raport gol nu înseamnă un text corect.
- **Distribuirea:**
  - binare gata compilate pentru Linux, macOS și Windows (amd64 și arm64), cu `SHA256SUMS`;
  - `install.sh`, fără Go;
  - sau `go install github.com/doITmagic/romana/cmd/romana@latest`.
- **Pluginul pentru Claude Code** declară serverul MCP (`.mcp.json`) și hook-ul (`hooks/hooks.json`). Uneltele se declară doar de citire, așa că le cheamă și Codex fără aprobare, chiar într-un sandbox doar de citire.

### Skillul

- **s6** („Caută cuvântul, nu-l presupune”) numește uneltele și ordinea lor: MCP, apoi CLI, apoi metoda de până acum. Mai spune:
  - un raport gol nu scutește de treceri;
  - ce face agentul cu `nota`.

  Fără unelte, skillul merge ca înainte; testul de independență trece.
- **Skillul și dicționarul se încarcă împreună.** Descrierea skillului spune acum că se folosește și când agentul are unelte de dicționar, iar instrucțiunile serverului MCP îi cer agentului să încarce întâi un skill pentru texte în română. Înainte, cu dicționarul conectat, Claude nu încărca skillul în 19 din 84 de rulări; acum îl încarcă în toate.
- **Fișierele mari din `references/` sparte pe subiecte**, ca agentul să citească mai puțin: `gramatica.md` → plus `gramatica-forme.md` și `gramatica-scriere.md`; `tipografie.md` → plus `majuscule-si-nume.md`; `ce-nu-e-greseala.md` → plus `ce-nu-e-greseala-stil.md`; `prieteni-falsi-si-calcuri.md` → plus `calcuri.md`. ID-urile regulilor rămân aceleași.

### Evals și unelte

- **Evals:**
  - patru brațe: fără skill, doar dicționar, doar skill, skill și dicționar (`--ambele --mcp`, pe Claude și pe Codex), cu tabelul „Patru brațe”;
  - 20 de cazuri noi pe cuvinte (`cuvinte-*`): variante, forme greșite și cuvinte pe care dicționarul nu le are, cu așteptarea nouă „neverificat”;
  - rezultatul final, pe 42 de cazuri, în medie pe rulare: cu skill și dicționar, Claude nu mai semnalează nicio formă corectă (7,5 doar cu skill) și ratează o greșeală, ca doar cu skill; Codex e la egalitate cu skillul singur la formele corecte (1,5) și ratează 3 greșeli, față de 2,5. Pe cuvinte, dicționarul scade greșelile scăpate de la 3,5 la 1,5 pe Claude și de la 1 la 0 pe Codex ([`evals/RAPORT-MCP.md`](evals/RAPORT-MCP.md), [`evals/RAPORT-CUVINTE.md`](evals/RAPORT-CUVINTE.md));
  - consumul în tokeni pe rulare (tabelul „Consum”);
  - pornirea skillului, măsurată și pe Codex.
- **Validatorul** limitează mărimea: `SKILL.md` până la 6.000 de cuvinte, fiecare fișier din `references/` până la 6.500.
- **Paza** blochează fișierele de bază de date și arhivele (`.sqlite`, `.db`, `.sql`, `.gz`).
- **Repo-ul devine public.** Documentele interne (starea, designul, planurile) nu mai sunt în repo. Runner-ul de evals nu mai are căi locale implicite: setul privat se ia din `ROMANA_EVALS_PRIVAT` (implicit `~/.local/share/romana/evals-privat`), iar `flux.json` din `ROMANA_FLUX`.
- **Corectat:** v0.1.0 avea de fapt 854 de reguli, dintre care 289 de normă (RO-SEM-247 coborâtă la recomandare și RO-CAL-507 nouă, ambele intrate înaintea tagului); README-ul și intrarea de mai jos spuneau 853 și 290.

## 0.1.0 (2026-10-22)

Prima versiune: skillul și uneltele cu care se verifică.

- **Skillul `romana`.** `SKILL.md` descrie cele trei moduri (redactare, corectură, verificare), cele șase niveluri, metoda pe treceri și profilurile de text. Cele 24 de fișiere din `references/` au 853 de reguli, dintre care 290 de normă, fiecare cu sursă.
- **Ce nu e greșeală:** 99 de forme corecte care par greșite, ca agentul să nu le „corecteze”.
- **Pluginul** pentru Claude Code și Codex: manifestele din rădăcină, din `.claude-plugin/` și din `.agents/`.
- **Evals:** 146 de cazuri publice, rulate cu și fără skill pe Claude și pe Codex, cu notare mecanică și cu un judecător separat pentru redactare. Rezultatele sunt în `evals/RAPORT.md`.
- **Unelte:** validatorul skillului, paza fișierelor, exportul pentru pagina de recenzie și testul de independență în container (modul static).

Rezultatele din `evals/RAPORT.md` (161 de cazuri, Claude și Codex): pragul e atins pe Claude la toate criteriile, iar pe Codex la toate în afară de redactare, unde diferența e de un singur caz. Rămân pentru 0.1.1: verificarea semnalează încă puțin prea mult pe presa reală, iar pe textele curate Codex mai face sugestii de stil; câteva nuanțe ale notării (date reformatate, marcaje pomenite în text); o rulare pe RONACC, corpusul academic de corectură gramaticală pentru română.
