# Romanian MCP tools

[How an agent uses the tools](../README.md#guide-for-ai-agents-using-the-mcp-tools) · [Guide in Romanian](../docs/mcp.md) · [Project and installation](../README.md) · [Contributor instructions](../AGENTS.md)

This reference covers the HTTP service and the local stdio server in this repository. The separate experimental service in [`v2/`](../v2/README.md) has its own code and README. Start with **`tools/list` on the connection the agent actually uses**. The two servers share a dispatcher and two tool names. Their inputs, evidence and output formats differ. A client may expose a smaller selection than the server.

## Feature inventory

### Mechanical checks and writing rules

1. Mechanical checks for selected spellings and punctuation spacing.
2. Corrected copy and findings with location, explanation and exceptions.
3. Search 854 writing rules by ID or keywords and retrieve the source.

### Dictionaries, forms and norms

4. Look up words and expressions by headword in DEX ’96 and ’98.
5. Find definitions containing all query terms in any order.
6. Resolve an inflected form to candidate lemmas.
7. Inspect inflected forms and grammatical labels.
8. Identify spellings that dexonline records only as unrecommended forms.
9. Read DOOM 3 articles with printed page and stress marks when recovered.
10. Search introductory DOOM 3 norms and retrieve section references.

### Senses and lexical relations

11. Inspect sense hierarchies, links between senses and their sources.
12. Look up synonyms by source sense.
13. Look up antonyms by source sense.
14. Look up diminutives and augmentatives.

### Text review and evidence selection

15. Report unknown forms and suggest spellings sharing the search key.
16. Flag the possible loss of diacritics across the text.
17. Select any combination of definitions, DOOM articles, forms and relations.
18. Combine mechanical findings, unknown forms and up to five evidence cards.
19. Request investigation of up to five words or expressions present in the text.
20. Rank up to three DEX hints per card by lexical overlap with the first occurrence’s context.
21. Associate DOOM norms and writing rules with selected terms.
22. Collect spelling and typography evidence with positions, attested spellings and sources, without corrections.

### Feedback, diagnostics and data management

23. Record structured agent feedback with an optional verified headword.
24. Report usage statistics and call outcomes.
25. Import dictionaries, senses and relations, extract DOOM articles and stress marks, and build search indexes.
26. Describe available tools in Romanian and English in HTML and plain text.

## Find the right entry point

| Agent's question | HTTP tool | Local stdio tool |
|---|---|---|
| Which mechanical fixes can I inspect together with a corrected copy? | `verifica_greseli` | `verifica_text` also checks dictionary coverage |
| What does the writing guide say? | `cauta_regula` | Read the [skill](../skills/romana/SKILL.md) separately |
| Which DEX entries contain these terms? | `cauta_dex` with `in_definitii` | No full-text tool |
| Which lemmas, inflections and relations match this spelling? | `cauta_cuvant` with optional `sectiuni` | `cauta_cuvant` with optional `sensuri` |
| Which passages merit another look? | `verifica_text` with optional `atentie` | `verifica_text` returns a corrected copy, lint and unknowns, with optional suggestions and a diacritics note |
| Which spellings are attested for this word group, and where is the punctuation suspicious? | `analizeaza_grafia` with optional `atentie` | Unavailable |
| How can I record a rating? | `trimite_feedback` if storage is configured | Unavailable |

A successful call confirms that the tool ran. An empty report leaves grammar, meaning, factual accuracy, coherence and style open for review. The code performs deterministic checks, SQL lookups and lexical ranking. It contains no general syntactic parser, embedding model or generative model in this path.

### First check without a live service

From the repository root with Go 1.26 and dependencies already cached, run the fixture tests. No dictionary download or external server is required.

```sh
ROMANA_FARA_RETEA=1 GOPROXY=off go test -count=1 ./mcp ./cmd/romana-public -run 'Test(InitializeSiLista|VerificaGreseli|CautaRegula|IntegratSelectiv|ListaUnelte|CautaCuvantSensuri)$'
```

On an existing local HTTP instance, these are independent diagnostic requests. Adjust the loopback port to match the instance. The first request reports the actual tool schemas.

```sh
curl -sS http://127.0.0.1:18744/mcp -H 'Content-Type: application/json' -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
curl -sS http://127.0.0.1:18744/mcp -H 'Content-Type: application/json' -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"verifica_greseli","arguments":{"text":"Am  pus masa."}}}'
```

For the second request, inspect `result.structuredContent.text_corectat` and `observatii[0]`. The corrected copy is `Am pus masa.` and the two spaces occupy UTF-8 bytes [2, 4). The source document remains under the caller's control.

## Which data is loaded?

[HTTP startup](../cmd/romana-public/main.go) loads the embedded rules, opens the configured indexes read-only, then optionally attaches a feedback writer. [Public.unelteLingvistice](public.go) builds the list.

| Startup configuration | Available linguistic tools |
|---|---|
| Neither index configured | `verifica_greseli` and `cauta_regula` |
| `ROMANA_DEX_PUBLIC` only | Both above plus `cauta_dex` |
| `ROMANA_DEX_PUBLIC` and `ROMANA_CUVINTE_PUBLIC` | All six, including `cauta_cuvant`, `verifica_text`, `analizeaza_grafia` and the `norme_doom` option on `cauta_regula` |
| Word index alone or a configured index that fails validation | Startup fails |

`ROMANA_FEEDBACK` enables `trimite_feedback` independently of the indexes if the file opens successfully. Failure logs a warning and leaves the linguistic tools available. The HTTP `initialize.instructions` string only mentions the first two tools. The introductory package comment in [server.go](server.go) also describes the original HTTP service. Use the runtime list for discovery.

### Provenance and boundaries

| Resource | Construction and contents | Consumers |
|---|---|---|
| Mechanical checks | [lint/lint.go](../lint/lint.go) implements explicit checks and exceptions in Go | All three text tools on HTTP and the local text tool |
| Writing guide | [reguli.go](../reguli.go) embeds [Markdown references](../skills/romana/references). [Incarca](../reguli/reguli.go) parses headings, levels and rule bodies, sorts by ID and builds lookup data | HTTP rule search and short references in selected cards |
| Local dictionary | [baza](../baza/baza.go) manages the database. [dex.Importa](../dex/importa.go) imports the official dexonline export into SQLite | Local stdio and CLI, input for both public index builders |
| Public DEX | [ExportaPublic](../dex/public.go) creates schema 2 with distributable DEX ’96 and ’98 definitions, headword keys, attribution, licence and a full-text index | HTTP headword and definition search, combined lookup, semantic evidence, optional feedback word validation |
| Public word index | [ExportaCuvinte](../dex/export_cuvinte.go) creates schema 1 with lemmas, forms, inflection labels, lexical links, DOOM 3 articles and introductory norms | HTTP combined lookup, integrated review, spelling evidence and optional norms in rule search |
| Structured local senses | [CautaCuSensuri](../dex/sensuri.go) follows entry, tree, meaning, source and relation tables | Local `cauta_cuvant` with `sensuri:true` and CLI `cauta --sensuri` |

The guide contains 854 rules in this revision. The family counts are CAL 115, COE 30, FID 28, GRA 123, IMP 32, INT 58, NUG 93, NUM 38, SEM 81, STI 157 and TIP 99. These are searchable documents. Only explicitly implemented checks execute automatically.

The two read-only files examined on 16 December 2026 (code at `466a367`) had the following **row counts**. These measurements identify one dataset. Rebuilding from other source material can change them.

| File and SHA-256 | Tables |
|---|---|
| `public-2528726.sqlite` · `c61866f90d355ee9d2c8f21259fc13e40f686fcd710e49e80470803ee017289d` | `definition` 65,535 including 4,836 from DEX ’96 and 60,699 from DEX ’98 |
| `cuvinte-397e280ec221.sqlite` · `397e280ec2212bbe4996cb5e3a5729568cbf2b62d446a0305b9144decfdb6c1d` | `articol` 65,301 · `norma` 2,912 · `lema` 321,229 · `forma` 2,279,446 · `functie` 106 · `legatura` 327,604 |

A form row binds a spelling to a lemma and grammatical function. Several rows can describe one spelling. [Normalizeaza](../dex/cauta.go) trims, lowercases, standardizes legacy Romanian characters and apostrophes, and preserves diacritics. `Cheie` also folds listed diacritics and removes hyphens. A matching key alone cannot establish the spelling used in the text.

### Building blocks for the indexes

With existing local input files, `ROMANA_FARA_RETEA=1 romana export-public "$DEX_OUT" --db "$LOCAL_DB" --offline` builds a new filtered DEX file. The [word index builder](../cmd/romana-cuvinte/main.go) takes `-baza`, `-norme`, `-destinatie` and exactly one of `-pdf` or `-xml`. The PDF path uses `pdftohtml` and [accent extraction](../internal/accent/accent.go) with `pdftocairo`. The XML path expects prepared input with accents. [Article extraction](../internal/doom) checks page coverage through the builder for pages 215–1140 of the 2021 edition. A page check cannot certify every accent or transcription.

[Norm import](../dex/norme_public.go) associates nonempty lines with section anchors in the introductory study. Dictionary articles and introductory norms have separate tables and query paths. Both builders use temporary files and refuse to overwrite existing destinations. Keep source material and databases outside Git. The [deployment files](../deploy/mcp) mount the filtered indexes separately from feedback storage.

### What a lexical relation means

The export joins a lexeme through entries and trees to a source meaning and then to a target tree. It retains `meaning.kind=0`, relation types 1–4 and source and target trees with status 0. The stored target is a description, potentially including a disambiguator. A relation belongs to its source sense. Applying it to every sense can change the meaning.

| Type | Snapshot rows | Direct HTTP lookup | Integrated HTTP review |
|---|---:|---|---|
| `sinonim` | 312,672 | Returned by sense | Supplies candidate search terms |
| `antonim` | 9,592 | Returned by sense | Filters opposite candidates without an independent positive match |
| `diminutiv` | 5,093 | Returned by sense | Unused in semantic ranking |
| `augmentativ` | 247 | Returned by sense | Unused in semantic ranking |

Different lexeme IDs can share the same spelling and links. The 327,604 rows therefore do not count unique word pairs. The HTTP lookup selects distinct tree, sense, number, type and target values for a lemma spelling. Paronyms such as „eminent” and „iminent” are documented in [writing rules](../skills/romana/references/paronime-si-pleonasme.md), outside those four relation types.

## HTTP tool reference

Each JSON example below is the `arguments` object of a `tools/call` request. Character limits count Unicode code points. Observation offsets count UTF-8 bytes, starting at zero with an exclusive end.

### verifica_greseli

```json
{"text":"Am  pus masa."}
```

[Public.apel](public.go) accepts nonblank text up to 200,000 characters and calls `lint.VerificaSiCorecteaza`. The linter checks cedilla variants of Romanian letters, certain older spellings with internal „î” and forms of „sînt”, the „vroiam” family, spaces before selected punctuation and repeated internal spaces. It recognizes protected regions such as code, URLs and formulas. Quoted passages retain older spellings and verb forms while punctuation spacing and cedilla checks can still apply. Names, foreign spellings, lists, aligned columns and bibliographic punctuation have specific exceptions.

The result includes `text_corectat`, `observatii` and `limite`. Each observation carries `inceput`, `sfarsit`, `fragment`, `propunere`, `mesaj`, `linie` and `context`. `regula` and `nota` are optional. Line numbers start at one. Multiple internal spaces have no dedicated rule ID. If more than 200 observations exist, `trunchiat.total` gives the count and the corrected copy still includes all mechanical changes. No dictionary or full rule search runs here.

### cauta_regula

```json
{"interogare":"RO-SEM-205","max":1}
```

```json
{"interogare":"cratima","max":3,"norme_doom":true}
```

[Colectie.Cauta](../reguli/reguli.go) accepts an exact rule ID case-insensitively or a query of up to 200 characters. The lexical path folds diacritics, removes common words and single-character terms and shortens words of six letters by one letter and longer words by two. It keeps up to 12 distinct search terms and matches word prefixes. A title hit scores three points, otherwise body occurrences contribute up to three. Multi-term phrase matches add six in the title or, only if absent there, three in the body. Ranking uses matched-term count, then score, then stable ID order.

The result has `interogare`, `total` and `reguli`, default five and maximum ten. Each rule has `id`, `titlu`, optional `nivel`, `fisier`, `url` and complete `text` including the written explanation and source where present. The URL targets the repository's main branch. The embedded text belongs to the running build.

`norme_doom:true` independently searches the introductory study using the same raw query. [CautaNorme](../dex/norme_public.go) requires all tokens, ranks the matches and returns `sectiune` and `text` snippets using the FTS5 snippet length setting of 48 tokens, limited to the smaller of `max` and five. A rule ID is not a DOOM section lookup. `total` counts guide rules only. Requesting norms without the word index yields a tool error.

### cauta_dex

```json
{"cuvant":"casă"}
```

```json
{"cuvant":"clădire locuință","in_definitii":true}
```

[Public DEX search](../dex/cauta_public.go) accepts up to 200 characters. By default it compares headword keys and ranks exact normalized spellings first. It does not resolve a full inflection paradigm. With `in_definitii:true`, it quotes letter and number tokens and combines them with FTS5 `AND` in any order. User input does not act as FTS syntax. Results sort by rank and row ID.

The response carries up to ten `definitii` with `titlu`, `sursa` and `text`, plus `atribuire`, `licenta`, `conditii` and optional `trunchiat`. Empty results describe the filtered editions only.

### cauta_cuvant

```json
{"cuvant":"reales","sectiuni":["forme","relatii"]}
```

[Combined lookup](../dex/cuvinte_public.go) accepts one nonblank word or expression on one line, up to 100 characters. Omit `sectiuni` for all sections or supply one to four distinct names. Unknown, repeated or empty selections fail validation.

The initial SQL query combines article headings, inflected forms and lemma spellings, prioritizing exact matches and limiting the first title list to 12. When `dex` is requested it adds DEX headings. Normalized titles are deduplicated. Each returned lemma needs data in at least one requested section. A phrase is looked up as a whole. Its parts need not produce a combined entry.

| Section | Per returned lemma | Bound |
|---|---|---:|
| `doom` | Extracted title, article text and printed page | 10 |
| `dex` | DEX definitions filtered to the lemma spelling | Up to 10 from the underlying search |
| `forme` | `text`, grammatical `functie` and `varianta` (present and true when dexonline does not recommend the form), requested form first | 32 |
| `relatii` | `arbore`, `sens`, optional `numar`, `tip` and `tinta` | 20 |

The envelope has `cuvant`, `leme`, `limite` and applicable `sursa_doom`, `atribuire_dex` and `licenta_dex`. At most five nonempty lemmas survive. Look for `trunchiat` on the result and individual lemmas. Earlier SQL candidate limits can also narrow coverage. A grammatical label describes a possible reading of a form. No sentence-level choice is made.

### verifica_text

```json
{"text":"Am pus mâncare pe masă pentru cină.","atentie":["masă"]}
```

The [HTTP handler](integrat.go) accepts nonblank text up to 20,000 characters. `atentie` is an optional array with up to five nonblank words or expressions of at most 100 characters each. Each must occur as a whole in the text, ignoring case. Letters, digits, combining marks, hyphens and underscores count as word material at the boundaries. Matching preserves diacritics and internal spacing. A missing target, multiline target or explicit `null` fails validation. An empty array is allowed.

#### Execution order and early exits

1. [verifica.Text](../verifica/verifica.go) runs lint, checks the words and then builds a corrected copy internally. It tokenizes the **original** text, skips protected spans and identifiers, caches normalized form checks and tries eligible hyphenated or elided forms in parts when whole-form lookup fails.
2. [StareForma](../dex/verifica_public.go) checks the exact spelling under its search key. It marks a spelling as unrecommended when every matching form row has `recomandata=0`. The `varianta` column plays no part: it is the position of a form inside its paradigm cell („mie”, „mi”, „îmi”). If no form matches, an exact article heading can establish presence. This step reads no definitions. Unknown spellings can receive up to five alternatives with the same key.
3. Possible names, acronyms, abbreviations and other unassessable items can carry `neverificat` internally. HTTP omits them and unknowns already covered by lint. With no Romanian diacritics anywhere and at least three unknown occurrences with suggestions, `fara_diacritice` carries a global note. Unknowns can still appear separately.
4. `verificaIntegrat` tries explicit targets in order, then unrecommended forms, then unknowns with suggestions among the first 50 retained unknowns. It deduplicates successful cards by normalized target and stops admitting cards after five. **No global relevance comparison occurs.** An ordinary known spelling receives no automatic card solely because a rule mentions it.
5. For each attempted target, `vecinatate` takes up to 90 characters on each side of its first whole occurrence. `fisaCuvant` calls combined lookup and retains exact lemma or inflection matches, except for unknown spellings with alternatives. No surviving lemma means no card.
6. For an explicit target, a single lemma must have multiple DOOM articles or multiple distinct DEX definition texts to pass. Multiple lemmas also qualify. Several senses inside one definition do not count separately. Unrecommended forms and unknowns already carry a reason and bypass this ambiguity test.
7. Only then does the tool obtain semantic hints, up to one introductory norm and up to two rule ID/title strings. The last two searches use the target alone. A rule reference is a lexical match, not a finding that the rule was broken.

#### How the semantic score works

[Semantica and pisteSemantice](../dex/semantic_public.go) start with the target and up to eight lemma IDs. Exact matches take precedence over fallback spellings. The query favors relation targets found in the surrounding text and distributes candidates across senses. It takes up to 12 rows per relation type for synonyms and antonyms before key deduplication.

The search fetches up to five DEX rows per lookup key and also runs a full-text `OR` over up to eight quoted search phrases of at least three characters. It checks phrase occurrence in candidate definitions and filters antonyms unless they have an independent search path. This query expands lexical evidence. It does not infer a nearby paronym from spelling similarity.

The context score ignores the target's tokens, words of two characters or fewer and a fixed list including „este” and „din”. Each distinct overlapping definition word contributes one point. Each distinct overlapping title word contributes two. Ties use search-path priority and stable order. **Zero-score candidates remain eligible.** Up to three distinct normalized titles survive, each with a source, reason and a definition excerpt bounded to 240 characters before the ellipsis.

#### What survives in the response

| Field | Meaning |
|---|---|
| `observatii` | Up to 200 mechanical findings with the same structure as `verifica_greseli` |
| `necunoscute` | Up to 50 retained occurrences with original offsets and optional spelling suggestions |
| `fise` | Up to five cards with `cuvant` and `motiv` plus optional evidence |
| `fise[].leme` | Up to two lemmas per card, each with at most one DEX excerpt of 220 characters before the ellipsis, two DOOM articles and three forms. The full relation list is removed. Individual lemmas can carry `trunchiat`. Taking only two lemmas does not itself set the report flag |
| `fise[].indicii_semantice` | Up to three ranked `titlu`, `text`, `sursa` and `motiv` records |
| `fise[].norme_doom` and `fise[].reguli` | At most one norm snippet and two short rule references |
| `fara_diacritice`, `trunchiat` | Optional global note and boolean capacity marker. A further target at capacity can set the marker before its eligibility is known |
| `limite` | Always present. Cards also cause attribution text to be appended |

Empty optional fields disappear. HTTP `verifica_text` omits `text_corectat`. A response containing only `limite` cannot identify which filter stopped the search. See the [Romanian walkthrough](../docs/mcp.md) for observed cases.

### analizeaza_grafia

```json
{"text":"Am  văzut două case.","atentie":["case"]}
```

The [handler](grafie.go) needs both public indexes. The text limit is 20,000 Unicode characters. Up to five optional terms of 100 characters each must be whole words or consecutive words in eligible text.

The tool reads the original text throughout. It scans delimiters and spacing, then uses the existing mechanical detectors and word verifier without applying replacements. This preserves existing lexical exceptions for elisions and prefixes. For groups of two to four consecutive words, the indexes are queried for spaced, joined and hyphenated spellings. Joined alternatives are shown when the spaced group is also attested. A rule for that pair must mention both spellings. A match can have an unrelated meaning.

The document flag for missing Romanian diacritics requires more than 40 eligible words and a majority recognized by the verifier. This is a heuristic. Distinct attested spellings alone do not trigger a consistency finding.

`cuvinte` counts eligible word occurrences. Each item in `indicii` points into UTF-8 bytes with an exclusive end. Lexical repetitions can share a first location and a count. The report rotates through requested terms, mechanical and punctuation findings, words, groups and document comparisons. It shows at most 20 items, fragments up to 100 characters and up to three exact lemmas per lookup. Check `trunchiat` for omissions. Alternatives share a search key or reflect a different word boundary. They are not replacement instructions. DEX editions and DOOM 3 page numbers refer to lemmas. Rule references include the original level and source. Follow a rule ID with `cauta_regula` for details and exceptions.

Code and addresses use the verifier’s existing exclusions. Abbreviations, bare domains, quote boundaries and proper names are heuristic. The tool does not evaluate meaning, agreement or style. An empty list cannot certify a text.

[Lexical evidence](grafie_lexic.go) and [punctuation evidence](grafie_semne.go) are collected separately. The response has these fields.

| Field | Meaning |
|---|---|
| `cuvinte` | Eligible word occurrences, outside code and addresses |
| `indicii` | Up to 20 items with `tip`, `fragment`, `inceput` and `sfarsit`, plus optional `aparitii`, `regula`, `nota`, `alternative` and `atestari` |
| `indicii[].atestari` | Exact lemmas with `lema` and optional `functii`, `dex` editions and `pagini_doom3` |
| `reguli` | The cited rules by ID, each with `titlu`, `nivel`, `sursa` and up to two DOOM 3 section titles in `sectiuni_doom3` |
| `fara_diacritice`, `trunchiat` | Optional document flag and capacity marker |
| `limite` | Always present |

The response never contains a corrected text. Daily quotas apply as for the other tools.

### trimite_feedback

```json
{"unealta":"verifica_text","parere":"incomplet"}
```

This is a write operation. [Input validation](feedback.go) accepts `unealta` set to `verifica_greseli`, `cauta_regula`, `cauta_dex`, `cauta_cuvant`, `verifica_text`, `analizeaza_grafia` or `server`, plus one `parere` from `util`, `neclar`, `prea_lung`, `incomplet`, `eroare`, `vreau_exemple`, `vreau_surse`, `vreau_variante` or `vreau_context`. Optional `cuvant` must match `^[a-zăâîșț]{1,50}$` and an exact normalized DEX headword. Omit it without DEX. Duplicate keys, extra properties and free-form comments are rejected.

[Storage](../cmd/romana-public/feedback.go) appends a JSON line containing UTC `data`, `unealta`, `parere` and optional `cuvant` to a regular mode-0600 file. The IP is used for an in-memory limit of ten successful entries per UTC day and is absent from the record. The file stops accepting records at 10 MiB. Success returns `{"inregistrat":true}`. Storage or feedback quota failure returns a tool error. A rating does not update dictionary entries or scoring.

## Local stdio server

Start with an existing dictionary and keep network access disabled for local work.

```sh
ROMANA_FARA_RETEA=1 romana mcp --offline --db "$HOME/.local/share/romana/dex-4.sqlite"
```

[cmdMCP](../cmd/romana/main.go) prepares the database in the background. The path comes from `--db`, then `ROMANA_DEX`, then the platform default (on Linux normally `~/.local/share/romana/dex-4.sqlite`, where the number is `dex.VersiuneSchema`). With network access allowed the database manager can obtain the official export on first use and check for updates in the background. A replacement file can be reopened between calls. Tools can be listed before the database is ready. A call during preparation or after a database failure returns an availability error.

### Local cauta_cuvant

```json
{"cuvant":"case","sensuri":true}
```

[Local lookup](../dex/cauta.go) groups inflection and definition-heading candidates by lexeme ID, ranks exact forms first, and can add a heading without a linked lexeme (ID 0). Up to 20 lemmas are returned. `exista` reflects whether any lemma was found. When none was found, `sugestii` can contain up to five same-key alternatives.

A local lemma may carry `id`, `forma`, `descriere`, `parte_de_vorbire`, `doom3`, `surse`, distributable `definitii`, `forme` with `eticheta`, `recomandata` and `varianta` (here, another form of the same paradigm cell; judge by `recomandata`), cross-references in `trimite_la` and a `nota`. Source names can exist without displayable text. `doom3` records lemma-level attestation in the export. It cannot certify every inflection. Follow a `nota` about a preferred cross-reference when reviewing variants.

With `sensuri:true` the local implementation walks useful sense nodes and their ancestors, retaining up to 64 per lemma with `sensuri_trunchiate` on overflow. Node fields describe the tree, parent, numbering, kind, available text, sources and outgoing relations. A source belongs to the node. It need not attest every relation. A relation points to a target tree. The public `sectiuni` option belongs to a different API.

### Local verifica_text

```json
{"text":"Am  pus masa."}
```

The local checker uses the local form table and shared [verifica.Text](../verifica/verifica.go). It accepts up to 200,000 characters and returns `text_corectat`, `lint`, `necunoscute` and `limite`, plus optional `fara_diacritice` and `trunchiat` with original list counts. Each list is limited to 200 items. Unknowns can include `neverificat` and `motiv`. Only lint edits enter the corrected copy. Local stdio offers neither integrated cards nor an `atentie` option.

## Protocol, operations and diagnostics

[proceseaza](server.go) handles JSON-RPC 2.0 messages. `initialize` reports protocol `2025-06-18`, server information, instructions and tools with `listChanged:false`. The other methods are `ping`, `tools/list` and `tools/call`. Batches are rejected. Notifications without IDs receive no JSON reply. Stdio reads and writes one JSON message per line and leaves diagnostics on stderr.

| Layer | What to check |
|---|---|
| HTTP | `POST /mcp` with `Content-Type: application/json`. Replies use HTTP 200, notifications 202. GET and DELETE return 405. No SSE stream or session is required |
| HTTP rejection | 403 restricted access, 413 oversized body, 415 unsupported content type, 429 rate or quota exceeded, 503 concurrency exhausted. Honor `Retry-After` where supplied |
| JSON-RPC `error` | −32700 invalid JSON, −32600 invalid request or batch, −32601 unknown method, −32602 invalid call parameters or unavailable tool |
| Tool result | `isError:true` carries an explanatory text. On success use `structuredContent` once. `content[0].text` is the same JSON serialized for text-only clients |
| Linguistic coverage | Inspect `limite`, counts, truncation and the evidence itself. A technically valid response can lack useful evidence |

[HTTP server settings](../cmd/romana-public/main.go) include `ADRESA` (default `:8080`), a 1 MiB body limit, a ten-second request context, eight concurrent MCP POST handlers and ten requests per second per IP with burst 50. The root serves a landing page or plain text. `/healthz` reports liveness. `OPENAI_APPS_CHALLENGE` configures the domain challenge.

The server derives the client address through Echo's `X-Forwarded-For` extractor with private networks and loopback trusted. A `tools/call` with a nonempty name can consume quota before dispatch even if the name or arguments later fail validation.

[Daily quotas](../cmd/romana-public/cota.go) count 2,000 tool calls per IP per UTC day in memory. Once at least 600 distinct rule IDs have been returned by `cauta_regula`, further rule searches are blocked for that day. A final response can cross the threshold. Known ChatGPT prefixes are exempt from these daily quotas. Rate, concurrency and feedback limits are separate.

**Network boundary.** Linguistic lookups use local files. The HTTP executable separately [fetches the ChatGPT address list](../cmd/romana-public/acces.go) at startup and every six hours, including in open mode. `ACCES=chatgpt` restricts `/mcp` to listed addresses and requires the first fetch to succeed. Otherwise failed startup lookup leaves the daily exemptions empty. A failed refresh keeps the old list. `ROMANA_FARA_RETEA=1` controls local database management and does not disable these public service features. Use the in-process tests for an offline check.

[Usage statistics](../cmd/romana-public/umami.go) require both `UMAMI_URL` and `UMAMI_SITE`. A bounded asynchronous queue can drop events. Events can include client information and the client IP is sent in the `True-Client-IP` header. The event builder handles initialization, tool discovery, the six linguistic calls listed below with data and quota diagnostics separately from feedback.

| Call | Tool-specific data eligible for statistics |
|---|---|
| `verifica_greseli` | Length and observed rule IDs |
| `verifica_text` | Technical status, including `ok` for a valid limits-only report. Checked text and cards are excluded |
| `analizeaza_grafia` | Technical status. The text, the requested terms and the evidence are excluded |
| `cauta_regula` | Count, IDs and up to 100 query characters after whitespace normalization when norms are omitted or false |
| `cauta_dex` and `cauta_cuvant` | A restricted lowercase exact matching headword or lemma. Definition-text searches are excluded from word reporting |

## Reproduce the checks

Set `DEX_INDEX` and `WORD_INDEX` to the two filtered files described above. Run from the repository root. Check for actual `PASS` lines because the real-index tests skip when their environment variables are missing.

```sh
ROMANA_FARA_RETEA=1 GOPROXY=off ROMANA_DEX_PUBLIC_TEST="$DEX_INDEX" ROMANA_CUVINTE_PUBLIC_TEST="$WORD_INDEX" go test -count=1 -v ./mcp ./cmd/romana-public -run 'Test(IndexPublicReal|DictionarPublicReal|IntegratSelectiv|Grafie|GrafieDepindeDeIndex|Semne|VerificaGreseli|CautaRegula|FeedbackHTTP|DiagnosticLexical|CautaCuvantSensuri|VerificaText|InitializeSiLista|ProtocolHTTP|ListaUnelte|EroriProtocol)$'
ROMANA_FARA_RETEA=1 GOPROXY=off go test -count=1 -v ./dex -run '^Test(SemanticaPublica|SectiuniGrafie)$'
```

[Real-index tests](../cmd/romana-public/cuvinte_real_test.go) cover combined sections, selective cards and norms. [DEX tests](../cmd/romana-public/dex_integrare_test.go) cover folded spellings and full-text results. [Integrated tests](integrat_test.go) cover validation and suppression. [Spelling evidence tests](grafie_test.go) and [punctuation tests](grafie_semne_test.go) cover positions, attested groups and protected regions. [Semantic tests](../dex/semantic_public_test.go) exercise ranking and antonym exclusion on controlled fixtures. [Protocol tests](server_test.go), [HTTP tests](../cmd/romana-public/main_test.go), [feedback tests](feedback_test.go) and [event tests](../cmd/romana-public/diagnostic_test.go) check separate contracts.

These tests do not establish general editorial accuracy. For a relevance comparison, keep the same text and indexes, compare automatic, single-target and expression calls, retain correct controls and inspect which evidence actually reached the agent.
