# Ce știe MCP romana și ce primește agentul

Textul descrie serverele din acest depozit, așa cum erau la 29 decembrie 2026. Ghidul de folosire pentru agenți, cu cereri și răspunsuri pentru fiecare unealtă, este în [README](../README.md#guide-for-ai-agents-using-the-mcp-tools). [README-ul tehnic](../mcp/README.md) descrie argumentele, câmpurile, interogările, limitele și testele. Aici urmărim informația de la sursă până la agent. Exemplele de rezultat provin din codul actual, rulat local, cu ambele indexuri. Serviciul experimental pentru modele mici este separat și are [propriul README](../v2/README.md).

## Inventarul funcționalităților

### Verificări mecanice și reguli de scriere

1. Verificări mecanice pentru anumite grafii și pentru spațiere.
2. Copie corectată și observații cu poziție, explicație și excepții.
3. Căutarea în cele 854 de reguli după ID sau cuvinte-cheie, cu indicarea sursei.

### Dicționare, forme și norme

4. Căutarea cuvintelor și expresiilor după titlu în DEX ’96 și ’98.
5. Căutarea inversă a definițiilor care conțin toți termenii, în orice ordine.
6. Identificarea lemelor posibile ale unei forme flexionare.
7. Consultarea formelor flexionare și a funcțiilor gramaticale posibile.
8. Identificarea grafiilor pe care dexonline le are numai ca forme nerecomandate.
9. Consultarea articolelor DOOM 3 cu pagina și accentul, când a putut fi extras.
10. Căutarea în normele introductive DOOM 3, cu indicarea secțiunii.

### Sensuri și relații lexicale

11. Consultarea ierarhiei sensurilor, a relațiilor dintre sensuri și a surselor lor.
12. Consultarea sinonimelor asociate sensului de origine.
13. Consultarea antonimelor asociate sensului de origine.
14. Consultarea diminutivelor și augmentativelor.

### Verificarea textului și selectarea informațiilor

15. Semnalarea formelor necunoscute și sugerarea grafiilor cu aceeași cheie de căutare.
16. Semnalarea posibilei pierderi a diacriticelor în întregul text.
17. Alegerea secțiunilor dorite dintre definiții, articole DOOM, forme și relații.
18. Verificarea integrată a textului cu observații mecanice, necunoscute și până la cinci fișe.
19. Investigarea la cererea agentului a cel mult cinci cuvinte sau expresii prezente în text.
20. Ordonarea a cel mult trei indicii DEX pe fișă după cuvintele comune cu vecinătatea primei apariții.
21. Asocierea normelor DOOM și a regulilor de scriere cu termenii analizați.
22. Strângerea indiciilor de ortografie și tipografie, cu poziții, grafii atestate și surse, fără corectare.

### Feedback, statistici și administrarea resurselor

23. Înregistrarea feedbackului structurat al agentului, cu posibilitatea de a indica un cuvânt-titlu confirmat în DEX.
24. Statistici de utilizare și diagnosticarea rezultatelor apelurilor.
25. Importul dicționarelor, al sensurilor și al relațiilor, extragerea articolelor și a accentelor DOOM și construirea indexurilor de căutare.
26. Prezentarea uneltelor disponibile în română și engleză, în format HTML și text simplu.

## Ce verifică atunci când îi trimiți un text?

Depinde de unealtă. Agentul alege apelul. Serverul nu le execută pe toate în lanț.

| Cerere | Ce se execută | Ce primește agentul |
|---|---|---|
| `verifica_greseli` pe HTTP | Verificările scrise în Go pentru câteva grafii și probleme de spațiere | O copie corectată, observații localizate și limitele verificării |
| `verifica_text` pe HTTP | Aceleași verificări mecanice, apoi verificarea formelor și, numai pentru anumite ținte, căutări în dicționare și reguli | Observații, necunoscute și fișe, când există. Câmpul `limite` apare întotdeauna |
| `analizeaza_grafia` pe HTTP | Aceleași verificări mecanice, fără înlocuiri, apoi semnele de punctuație, delimitatorii și grafiile atestate ale grupurilor de două până la patru cuvinte | Cel mult 20 de indicii cu poziție, atestări și regulile citate. Nu întoarce niciodată un text corectat |
| `verifica_text` pe stdio | Verificările mecanice și căutarea formelor în baza instalată local | O copie corectată, `lint`, `necunoscute` și limite. Aici nu există fișe sau argumentul `atentie` |

Niciunul dintre aceste apeluri nu scrie în documentul utilizatorului. O copie corectată este un câmp al răspunsului. Agentul decide ce preia.

## De unde provin informațiile?

**Codul de verificare mecanică.** [lint](../lint/lint.go) caută litere românești cu sedilă, anumite grafii vechi, forme din familia „vroiam”, spații înaintea unor semne de punctuație și spații multiple între cuvinte. Are excepții pentru cod, adrese, formule, citate, nume și anumite alinieri. Poate semnala spațiul dinaintea virgulei fără să stabilească dacă fraza cere acea virgulă. O observație poate trimite la o regulă. Algoritmul care a găsit-o este scris separat în Go.

**Colecția de 854 de reguli.** [Fișierele Markdown](../skills/romana/references) intră în binar la compilare. [Pachetul reguli](../reguli/reguli.go) extrage ID-ul, titlul, nivelul și textul fiecărei reguli. La `cauta_regula` agentul poate cere direct un ID sau poate căuta după cuvinte. Primește implicit cel mult cinci reguli integrale, cel mult zece la cerere, numărul total de potriviri și legături spre sursă. Nivelul de recomandare sau de uz disputat contează în decizia editorială. Colecția cuprinde și cazuri în care o formulare trebuie păstrată.

**DEX.** Indexul HTTP cuprinde definiții din edițiile ’96 și ’98. `cauta_dex` caută după titlu. Cu `in_definitii:true` caută toate cuvintele cerute în corpul definițiilor, indiferent de ordine. Sunt disponibile cel mult zece rezultate, cu titlu, sursă, text și informațiile de atribuire. O căutare după titlu poate rata o formă flexionară. Pentru trecerea de la formă la lemă există `cauta_cuvant`.

**DOOM 3.** Avem două resurse distincte în indexul HTTP. Articolele de dicționar provin din ediția tipărită din 2021 și includ pagina. Sunt extrase automat, iar accentul poate lipsi. Normele introductive sunt fragmente separate, cu secțiune. Pentru un articol cerem `cauta_cuvant` cu secțiunea `doom`. Pentru o problemă precum scrierea cratimei cerem `cauta_regula` cu `norme_doom:true` și cuvinte de căutare. Același șir este căutat independent în cele două colecții. Un ID al proiectului nu indică automat un paragraf DOOM.

**Formele și funcțiile gramaticale.** [Indexul de cuvinte](../dex/export_cuvinte.go) leagă forma de lemă și de etichete gramaticale. În datele verificate, „reales” apare ca participiu al verbului „realege” și ca adjectiv. „Uitați” are interpretări verbale și adjectivale. Aceste etichete sunt posibilități. Codul actual nu identifică automat funcția cuvântului în propoziție, subiectul sau predicatul.

**Relațiile lexicale.** Cele peste 327.000 de înregistrări din indexul verificat sunt legături de sinonimie, antonimie, diminutiv și augmentativ. O legătură pleacă de la un anumit sens și indică un arbore de destinație. Două leme cu aceeași grafie pot avea legături identice. La „original”, 20 de rânduri din index dau zece relații distincte după gruparea folosită de căutarea publică.

| Sensul din arborele pentru „original” | Câteva ținte |
|---|---|
| 1 | autentic, primitiv |
| 2 | inedit, nou, personal |
| 3 | bizar, ciudat, excentric |

„Originar” nu apare între sinonimele lui „original”. Contrastul dintre cele două cuvinte este explicat separat în [RO-SEM-209](../skills/romana/references/paronime-si-pleonasme.md). O căutare limitată la sinonime nu poate recupera această relație din tabelul respectiv.

## Ce diferență face alegerea uneltei?

| Informația urmărită | Apel HTTP și argumente |
|---|---|
| Regula integrală pentru cele două paronime | `cauta_regula` cu `{"interogare":"RO-SEM-209"}` |
| Formele și relațiile fără articolele lungi | `cauta_cuvant` cu `{"cuvant":"original","sectiuni":["forme","relatii"]}` |
| Definițiile și articolul DOOM pentru alternativa examinată | `cauta_cuvant` cu `{"cuvant":"originar","sectiuni":["dex","doom"]}` |
| Definiții în care apar împreună mai mulți termeni | `cauta_dex` cu `{"cuvant":"clădire locuință","in_definitii":true}` |
| Norme introductive și reguli ale proiectului | `cauta_regula` cu `{"interogare":"cratima","norme_doom":true,"max":2}` |

În `cauta_cuvant`, omiterea lui `sectiuni` cere toate cele patru secțiuni. Agentul poate primi până la cinci leme, fiecare cu cel mult 20 de relații. În `verifica_text`, serverul elimină lista relațiilor din fișă. Folosește unele sinonime pentru căutări suplimentare, iar antonimele la filtrare. Diminutivele și augmentativele nu participă la ordonarea indiciilor.

## Traseul unei fraze prin verifica_text pe HTTP

1. [verificaIntegrat](../mcp/integrat.go) acceptă cel mult 20.000 de caractere. Agentul poate marca în `atentie` până la cinci cuvinte sau expresii prezente în text, de cel mult 100 de caractere fiecare.
2. [verifica.Text](../verifica/verifica.go) rulează întâi verificarea mecanică, apoi parcurge cuvintele din original. La sfârșit calculează intern o copie corectată. La această trecere, [StareForma](../dex/verifica_public.go) verifică existența și dacă dexonline recomandă forma. Rezultatele se păstrează pentru formele repetate din aceeași cerere.
3. Pentru o formă absentă se pot încerca părțile despărțite prin cratimă sau apostrof. Unele nume, sigle și abrevieri rămân neverificate. Sugestiile folosesc aceeași cheie după eliminarea cratimei și a diacriticelor recunoscute. Un cuvânt necunoscut nu devine automat greșeală.
4. Raportul public păstrează până la 200 de observații și 50 de necunoscute, după eliminarea celor neverificate sau semnalate deja de verificatorul mecanic. Lipsa completă a diacriticelor și cel puțin trei apariții necunoscute cu sugestii pot genera o notă globală.
5. Se încearcă fișe, în ordine, pentru țintele agentului, formele nerecomandate și necunoscutele cu sugestii. Încap cinci fișe. O formă obișnuită, atestată, poate încheia aici traseul fără căutarea sensului. Același cuvânt nu primește câte o fișă pentru fiecare apariție.
6. Pentru fiecare țintă încercată se extrag până la 90 de caractere de fiecare parte a primei apariții întregi. Se caută termenul în indexurile combinate. Fără o lemă păstrată, verificarea țintei se oprește. O expresie poate eșua aici chiar dacă toate cuvintele sale sunt în dicționar.
7. Pentru o țintă explicită, o singură lemă cu un singur articol DOOM și o singură definiție DEX distinctă nu deschide fișa. Mai multe sensuri numerotate în aceeași definiție nu echivalează cu mai multe definiții. O formă marcată separat ca nerecomandată sau necunoscută cu sugestii poate fi reconsiderată pe acel traseu.
8. Abia pentru fișele admise se caută până la trei indicii semantice, un fragment din normele introductive și două reguli scurte. Normele și regulile primesc drept interogare termenul izolat. În fișă, regula are doar ID și titlu.

[Algoritmul de ordonare](../dex/semantic_public.go) favorizează întâi relațiile ale căror ținte apar în vecinătate. Compară cuvintele rămase din context cu titlul și definiția fiecărui candidat. Un cuvânt distinct comun cu definiția valorează un punct, iar unul comun cu titlul valorează două. La egalitate contează ordinea căutărilor. Se pot întoarce și rezultate cu zero puncte. Scorul nu este transmis agentului.

## Ce întorc uneltele pe fraze de probă

Frazele sunt scrise pentru această pagină. Le-am trimis codului actual, cu ambele indexuri, refăcute local la 29 decembrie 2026.

### Cu verifica_text

În fiecare rând am folosit aceeași frază în trei apeluri. Am trimis mai întâi doar `text`, apoi am adăugat un cuvânt în `atentie`, apoi expresia.

| Fraza trimisă | Ținta și rezultatul pentru cuvânt | Expresia încercată |
|---|---|---|
| Colegul meu este original din Bistrița. | „original” a dat original, inedit, bizar și regulile de traducere RO-CAL-051 și RO-CAL-501 | „original din” |
| Pe afiș scrie că zona cu pericol eminent este lângă gară. | „eminent” a dat numai `limite` | „pericol eminent” |
| Primarul a fost reales din nou în funcție. | „reales” a dat realege, realegere și RO-GRA-091, RO-STI-233 | „reales din nou” |
| Vecinul dator vrea să mă facă uitat pe acești bani. | „bani” a dat băni, ban, argint și RO-NUG-069, RO-GRA-029 | „pe acești bani” |

**Toate cele patru apeluri fără țintă și toate cele patru apeluri cu expresia au întors numai câmpul `limite`.** Răspunsul singur nu arată unde s-a oprit căutarea. Următoarele explicații provin din confruntarea codului cu indexurile.

La „original”, două articole DOOM permit fișa. Cuvintele rămase din vecinătate („colegul”, „meu”, „Bistrița”) nu apar în definițiile celor trei indicii, deci contextul nu le poate ordona. Pentru proveniență, agentul poate consulta separat RO-SEM-209.

La „eminent”, filtrul de la pasul 7 oprește căutarea. Regula RO-SEM-205 este disponibilă separat. Agentul trebuie să verifice dacă textul vorbește despre un pericol pe cale să se producă. Simpla menționare a unui pericol nu stabilește urgența.

La „reales”, RO-SEM-202 oferă criteriul relevant pentru repetare. O altă realegere poate justifica adverbul. Dacă formularea aparține unei declarații citate, agentul trebuie să țină seama și de fidelitatea citatului.

La „bani”, problema este construcția „să mă facă uitat pe acești bani”. Un sinonim pentru substantiv nu explică rolul pronumelui sau al prepoziției.

**Formele obișnuite nu primesc fișă.** „Mie”, „mi” și „îmi” stau în aceeași căsuță a paradigmei din dexonline și sunt toate recomandate. Un text cu „îmi” primește deci numai `limite`. Fișa automată apare doar la formele pe care dexonline nu le recomandă, de exemplu „demaraseți”, și la cuvintele necunoscute care au sugestii. Nici acolo fișa nu este o corectură.

### Cu analizeaza_grafia

| Fraza trimisă | Ce primește agentul | Ce rămâne de judecat |
|---|---|---|
| Nu apare nici o explicație. | „nici o” este atestat, la fel și „nicio”, cu regula RO-GRA-084 | Aici „nicio” este forma potrivită. În „nici o casă, nici două”, grafia separată este corectă |
| Bună dimineața! | „bună dimineața” este atestat, la fel și „bună-dimineața” | Salutul se scrie separat. Cratima ține de numele plantei |
| Doi prim miniștri. | Grafia cu cratimă „prim-miniștri” este atestată, cu regula RO-GRA-082 | Funcția se scrie cu cratimă |
| Vine,apoi pleacă. | Virgula este între litere, fără spațiu, cu regula RO-TIP-068 | Lipsește spațiul de după virgulă |
| „Nu plec“, a spus el. | Ghilimele mixte, cu regula RO-TIP-055, care este o recomandare | Perechea recomandată este „…” |
| Am  văzut două case. | Două spații consecutive, la octeții [2, 4) | Spațiul în plus se elimină |

Cele patru fraze din tabelul anterior nu primesc niciun indiciu de la această unealtă. Problemele lor țin de sens și de construcție, nu de grafie.

## Ce mai trebuie să știe agentul

**Descoperirea uneltelor.** Înainte de adăugarea indexurilor publice, serverul HTTP avea `verifica_greseli` și `cauta_regula`. Cu indexul DEX se adaugă `cauta_dex`. Cu ambele indexuri apar `cauta_cuvant`, `verifica_text` și `analizeaza_grafia`. Configurarea feedbackului este independentă. Instrucțiunile din `initialize` enumeră încă doar primele două unelte. Lista disponibilă trebuie verificată prin `tools/list`.

**Serverul local.** `romana mcp` pornește pe stdio și folosește baza locală. Aici `cauta_cuvant` poate furniza atestarea lemei, sursele, formele cu etichetă (după `recomandata` se vede care e de folosit), trimiteri la alte leme și, cu `sensuri:true`, nodurile arborelui de sensuri. Indicatorul `doom3` privește lema. Este diferit de articolul cu pagină primit prin HTTP. O bază locală în curs de pregătire poate întoarce o eroare de disponibilitate.

**Feedback și statistici.** `trimite_feedback` scrie o evaluare prestabilită, cu un singur cuvânt-titlu DEX opțional. Statisticile sunt separate. La `verifica_text` și la `analizeaza_grafia` intră în statistici numai starea apelului, nu și textul. Un raport cu numai `limite` poate avea starea `ok`. La `cauta_regula`, fără solicitarea normelor DOOM, interogarea poate intra în statistici. [README-ul tehnic](../mcp/README.md) precizează câmpurile, limitele și condițiile de transmitere.

**Interpretarea răspunsului.** Agentul poate citi direct `structuredContent`. Aceeași informație apare serializată în `content[0].text`. Nu este necesar să folosească ambele copii. Pentru conținutul complet al unei reguli scurte din fișă, agentul poate cere ID-ul exact. Pentru relații, poate limita `cauta_cuvant` la `["relatii"]`. Aceste apeluri suplimentare sunt alegeri ale agentului.
