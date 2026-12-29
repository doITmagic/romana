![romana: a Romanian writing skill for AI agents and a local Romanian dictionary tool (CLI and MCP server) built on dexonline](docs/assets/romana-banner.png)

<div align="center">

[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](./LICENSE)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8.svg)](https://go.dev/)
[![MCP](https://img.shields.io/badge/MCP-2025--06--18-green.svg)](https://modelcontextprotocol.io)
[![Agent Skill](https://img.shields.io/badge/Agent%20Skill-Claude%20Code%20%7C%20Codex-blueviolet.svg)](./skills/romana/SKILL.md)

</div>

# romana: Romanian that reads like Romanian

> **A writing skill for AI agents, and a local dictionary that backs it up.** The agent writes, corrects and reviews Romanian by the norms of the Romanian Academy, and leaves alone the forms that were right all along.

<!-- AI agents: to use the MCP tools, read the section „Guide for AI agents: using the MCP tools” below. AGENTS.md has the commands and limits for working on this repository; llms.txt is a short map of it. -->

*Un skill pentru agenții AI (Claude Code, Codex) care scriu, corectează și verifică texte în română, plus un dicționar local construit pe exportul oficial dexonline. Fără instalare: serverul MCP public `https://mcp.doitmagic.ro/mcp`.*

Language models write Romanian that is grammatical but often sounds translated: English calques („a face sens”), false friends („a aplica pentru un post”), wrong numerals („25 ani”), missing or cedilla diacritics. Asked to fix a text, they also "correct" forms that were right all along, such as „Dați click” or „orice întârzieri”. `romana` gives the agent the rules, the sources behind them and, just as important, the list of things that are *not* errors.

## Ways to use it

| Use it as | What you get | Where |
|---|---|---|
| **Plugin** (recommended) | the skill, plus the dictionary as MCP tools, plus a hook that checks every file the agent writes | Claude Code. In Codex the plugin brings the skill and the [public MCP server](#public-mcp-server); add the local MCP server by hand. In claude.ai and ChatGPT it brings the skill and the public MCP server |
| **Skill only** | the 854 rules the agent reads while it writes, corrects or reviews; no binary, no network | any agent that reads Agent Skills (Claude Code, Codex, Cursor, Gemini CLI, Copilot …) |
| **MCP server only** | dictionary lookups (`cauta_cuvant`) and text checks (`verifica_text`), without the rules | any MCP client |
| **Public MCP server** | `https://mcp.doitmagic.ro/mcp`, no install. Includes the safe-error check (`verifica_greseli`) and the 854 rules (`cauta_regula`), plus `cauta_dex` where enabled | any MCP client that takes a URL (ChatGPT, claude.ai, Cursor …) |
| **CLI** | `romana cauta` and `romana verifica` in a terminal or a script | people, CI |

The plugin, the MCP server and the CLI use the `romana` binary: one prebuilt file, no Go needed. On first use it downloads the official dexonline export (~360 MB) and builds a local database (~300 MB) in about a minute.

> **No install: the public MCP server.** Add `https://mcp.doitmagic.ro/mcp` as a remote MCP server in ChatGPT, claude.ai, Claude Code, Codex, Cursor or VS Code and the assistant gets `verifica_greseli` (the sure errors) and `cauta_regula` (the 854 rules). Free and read-only; it keeps no texts. Setup for each app: [Public MCP server](#public-mcp-server).

**Which one?** In our tests the skill does most of the work. The dictionary adds to it on rare words, neologisms and variants that DOOM 3 does not record. On its own, the MCP server helps only with word lookups ([Results](#results)).

> **For an AI agent asked to install this:**
> 1. Install the plugin straight from GitHub, no clone needed: `claude plugin marketplace add doITmagic/romana`, then `claude plugin install romana@romana` (in Codex: `codex plugin marketplace add doITmagic/romana`, then `codex plugin add romana@romana`).
> 2. Install the binary and run `romana cauta casă` once, so the dictionary is built.
> 3. In Codex, register the MCP server.
> 4. Go through [Check it works](#check-it-works) and report which steps passed.
>
> Do not send requests to dexonline.ro yourself: the binary downloads the export it needs. Commands and limits for working on this repository: [AGENTS.md](AGENTS.md).

**Jump to:** [Install](#install) · [How to use it](#how-to-use-it) · [Guide for AI agents](#guide-for-ai-agents-using-the-mcp-tools) · [See it work](#see-it-work) · [Check it works](#check-it-works) · [Results](#results) · [What it does](#what-it-does) · [The dictionary tool](#the-dictionary-tool) · [More from DO IT MAGIC](#more-from-do-it-magic)

---

## Install

Pick one: [Plugin](#plugin-recommended) · [Skill only](#skill-only) · [MCP server only](#mcp-server-only) · [Public MCP server](#public-mcp-server). The plugin and the MCP server also need [the `romana` binary](#the-romana-binary).

### Plugin (recommended)

**Claude Code** gets the full plugin: the skill, the MCP server and the hook.

```bash
claude plugin marketplace add doITmagic/romana
claude plugin install romana@romana
```

Then [install the binary](#the-romana-binary) and build the dictionary once with `romana cauta casă`. The skill appears as `romana:romana`. The MCP server starts once `romana` is on `PATH`; the hook also finds it in `~/.local/bin` or `~/go/bin`. You can also just give the agent the address of this repository and ask it to install the plugin: it runs the same commands. From a clone, for one session only, without installing: `claude --plugin-dir .`.

**Codex** reads the skill from the plugin; the plugin's MCP server entry and its hook are only for Claude Code:

```bash
codex plugin marketplace add doITmagic/romana
codex plugin add romana@romana
```

Then [install the binary](#the-romana-binary) and add the server by hand to `~/.codex/config.toml`, as under [MCP server only](#mcp-server-only).

**claude.ai** (web and desktop app): Customize → Plugins → Add → **Add marketplace** → *Add from a repository* → `doITmagic/romana` → Sync, then **Add** on Romana. With *Sync automatically* on, new versions arrive by themselves. You get the skill and the [public MCP server](#public-mcp-server). The local dictionary server and the hook need the binary, so they do not run there.

**ChatGPT** (plugins for Codex): Plugins → Add → *Upload plugin archive*, with [`romana-plugin.zip`](https://github.com/doITmagic/romana/releases/latest/download/romana-plugin.zip) from the latest release, then *Install*. The archive holds the skill and the [public MCP server](#public-mcp-server), without the local dictionary and the hook.

### Skill only

No binary and no network.

- **Claude Code:** copy `skills/romana/` from a clone (`git clone https://github.com/doITmagic/romana.git`) to `~/.claude/skills/romana/`.
  - You can also install the plugin without the binary. The skill works; the MCP server then shows as failed in `/mcp`, and the hook stays silent.
- **Codex:** the two `codex plugin` commands above.
- **claude.ai and ChatGPT:** the plugin brings the skill and the public MCP server, never the local binary; see above.
- **Other agents** (Cursor, Gemini CLI, Copilot and others): copy `skills/romana/` into the directory where your tool looks for Agent Skills (see its documentation). We test Claude Code and Codex.

### Public MCP server

`https://mcp.doitmagic.ro/mcp` (Streamable HTTP) is free and open to any AI assistant. How an assistant should call each tool and read its answer is in the [Guide for AI agents](#guide-for-ai-agents-using-the-mcp-tools). The [MCP implementation reference](mcp/README.md) covers schemas, data sources and internals, and there is a [walkthrough in Romanian](docs/mcp.md).

| Tool | What it does | Needs |
|---|---|---|
| `verifica_greseli` | the errors that do not depend on context, with the corrected text | nothing |
| `cauta_regula` | the 854 rules of the skill, by ID or by words, with level, examples and source | nothing; `norme_doom` needs the word index |
| `cauta_dex` | definitions from DEX ’96 and ’98, by headword or by meaning | the DEX index |
| `cauta_cuvant` | DOOM 3 articles, definitions, inflections and lexical relations of a word | both indexes |
| `verifica_text` | a review of a text: certain errors, unknown words, evidence cards | both indexes |
| `analizeaza_grafia` | spelling and typography evidence, with positions and sources | both indexes |
| `trimite_feedback` | records a preset rating of a tool | a feedback directory |

`tools/list` shows what a given server offers. To build the two indexes for your own server, see [Building the filtered dictionary](#building-the-filtered-dictionary).

To enable `trimite_feedback`, mount a private directory, writable by the container user, through `ROMANA_FEEDBACK_DIR` and `deploy/mcp/docker-compose.feedback.yml`. The tool writes the UTC time, the tool name, the option and an optional verified DEX headword to a private JSONL file. The server accepts up to ten ratings per IP per UTC day per running instance. Archive the file before it reaches 10 MiB to keep accepting new ratings.

**ChatGPT:** install [`romana-plugin.zip`](https://github.com/doITmagic/romana/releases/latest/download/romana-plugin.zip) as above; the archive already includes the server.

**claude.ai** (web and desktop app): Customize → Connectors → *Add custom connector*, URL `https://mcp.doitmagic.ro/mcp`, no authentication.

**Claude Code:**

```bash
claude mcp add --transport http romana-public https://mcp.doitmagic.ro/mcp
```

**Codex:** the plugin installed from `doITmagic/romana` already includes it (`mcp.json`). By hand, in `~/.codex/config.toml`:

```toml
[mcp_servers.romana-public]
url = "https://mcp.doitmagic.ro/mcp"
```

**Cursor**, in `~/.cursor/mcp.json`:

```json
{ "mcpServers": { "romana-public": { "url": "https://mcp.doitmagic.ro/mcp" } } }
```

**VS Code** (GitHub Copilot chat and agent mode), in `.vscode/mcp.json`:

```json
{ "servers": { "romana-public": { "type": "http", "url": "https://mcp.doitmagic.ro/mcp" } } }
```

**GitHub Copilot coding agent**, on github.com: the repository's Settings → Copilot → Coding agent → MCP configuration:

```json
{ "mcpServers": { "romana": { "type": "http", "url": "https://mcp.doitmagic.ro/mcp", "tools": ["*"] } } }
```

The agent can then check the Romanian texts it writes in pull requests. For a check that runs on every pull request without an agent, use the [GitHub Action](#github-action).

**Limits**, so that the server stays fast for everyone: 10 requests per second from the same address (bursts up to 50), 8 requests processed at once, texts up to 200,000 characters (1 MiB per request), `cauta_regula` queries up to 200 characters, 10 seconds per request; the container has half a CPU and 128 MB of memory. Per address and per day (UTC): 2,000 tool calls and 600 different rules from `cauta_regula`; ChatGPT's published addresses are exempt, since all its users share them. Over a limit the server answers `429` or `503` with `Retry-After`. All the rules are on GitHub anyway, in [`skills/romana/references/`](skills/romana/references/).

**Privacy:** checked texts stay in memory only while the answer is computed and are never stored. Usage statistics record the tool, the client app, the country, `cauta_regula` queries and the IDs of the rules found, not the texts; see [PRIVACY.md](PRIVACY.md) and [TERMS.md](TERMS.md).

**Run your own:** the code is `cmd/romana-public` (Go, Echo v5), and `deploy/mcp/` runs it in Docker behind nginx-proxy: `docker compose -f deploy/mcp/docker-compose.yml up -d --build`.

### Version 2 (experimental)

[`v2/`](v2/README.md) is a separate MCP service for small models, with its own Go module. It has a single tool, `verifica_text`, which runs every analysis in one call: unknown words, spellings and forms that differ from DOOM 3, and agreement between neighbouring words („o medic” → „un medic”). With `corecteaza: true` it also returns the text with the certain fixes applied. You build its database locally. It is not part of the released binaries or of the public server at `mcp.doitmagic.ro`. Its [README](v2/README.md) (in Romanian) covers setup, limits and tests.

### MCP server only

The dictionary tools in any MCP client, without the skill. [Install the binary](#the-romana-binary) and run `romana cauta casă` once, then register the server.

**Claude Code:**

```bash
claude mcp add romana -- romana mcp
```

**Codex**, in `~/.codex/config.toml`:

```toml
[mcp_servers.romana]
command = "romana"
args = ["mcp"]
```

<details>
<summary><b>Other MCP clients</b></summary>

Clients that read an `mcpServers` block (Claude Desktop, Cursor and others) take the same entry:

```json
{
  "mcpServers": {
    "romana": { "command": "romana", "args": ["mcp"] }
  }
}
```

We test Claude Code and Codex. Other clients should work, since the server speaks plain MCP over stdio, but they are not in our test runs.

</details>

### The `romana` binary

You do not need Go. On Linux and macOS:

```bash
curl -fsSL https://raw.githubusercontent.com/doITmagic/romana/main/install.sh | sh
```

The script picks the archive for your system from GitHub Releases, checks it against `SHA256SUMS`, and installs `romana` into `~/.local/bin`. `ROMANA_DIR` changes the directory and `ROMANA_VERSIUNE` picks a version. It tells you if the directory is not on `PATH`.

<details>
<summary><b>Windows, with Go, or from source</b></summary>

- **Windows:** download the `.zip` for your architecture from the Releases page, put `romana.exe` in a folder and add that folder to `PATH`. The CLI and the MCP server work (use the entry under [Other MCP clients](#mcp-server-only)); the plugin hook does not run on Windows, because Windows has no `sh`.
- **With Go:** `go install github.com/doITmagic/romana/cmd/romana@latest`.
- **From source** (also before the first release is published), in the clone: `go build -o ~/.local/bin/romana ./cmd/romana`. A binary built from source reports its version as `romana dev`; the release binaries report the tag.

</details>

Then build the dictionary once, before the MCP server first starts:

```bash
romana cauta casă
```

The first run downloads the official dexonline export (GPL v2+, about 360 MB) and builds a local SQLite database in about a minute; later lookups answer at once. Nothing is downloaded again until the export changes. The binary also works on its own, as a CLI: see [The dictionary tool](#the-dictionary-tool).

---

## How to use it

Once romana is installed (skill, plugin or [public MCP server](#public-mcp-server)), you just talk to your assistant in plain words. It picks the right tool by itself; if it does not, name the tool in the request („folosește verifica_greseli”).

| You ask | What the assistant does |
|---|---|
| „Corectează e-mailul de mai jos și spune-mi ce ai schimbat.” | corrects what is objectively wrong, only suggests matters of taste, and lists the changes with their rules (skill; `verifica_greseli` for the sure errors) |
| „Verifică textul acesta, nu-l rescrie: …” | reports each problem with its level (norm, recommendation, disputed) and reason, without touching the text (skill) |
| „Scrie o descriere de produs pentru magazinul online, în română firească.” | writes directly in Romanian, without calques, then rereads the draft against the rules (skill) |
| „Are diacritice greșite textul acesta? …” | finds ş/ţ with a cedilla, „î” inside words, „sînt”, „vroiam”, bad spacing, and gives the fix for each (`verifica_greseli`) |
| „E corect «a face sens»? Arată-mi regula.” | finds RO-CAL-063 and answers with the rule, its level and source: „a avea sens” (`cauta_regula`) |
| „Ce spune regula RO-TIP-027?” | returns the full rule, with examples and source (`cauta_regula`) |
| „E corect «Prețurile sunt scumpe»?” | says it is correct and leaves it alone, with the rule from the list of things that are *not* errors (`cauta_regula`, RO-NUG-127) |
| „Caută «degivrat» în dicționar.” | looks the word up in the local dexonline database: it is not in DOOM 3, use „dejivrat” (`cauta_cuvant`, local binary only) |

Tips:

- **Say what you want done:** *write* („scrie”, „rescrie”, „tradu”), *correct* („corectează”) or *check* („verifică”, „e corect?”). Each mode changes the text differently; „verifică” never rewrites it.
- **Say who will read it** if it matters (press, marketing, an e-mail, an interface, documentation): the register follows.
- **Ask for the rules** („cu regulile aplicate”) when you want to see why something changed; every rule has an ID you can look up later.
- **Dictionary coverage varies.** Check the server’s tool list. Missing entries alone cannot establish an error.

## Guide for AI agents: using the MCP tools

This section is written for the AI that calls the tools. Every request and answer below was run on this version of the code on 29 December 2026, with both indexes built locally; „…” marks what was cut for length. Field names and messages are in Romanian, as the server returns them.

### The five rules

1. **Read the text yourself first.** The tools look up words, spellings, spacing and rules. They do not judge meaning, agreement, coherence, word order or style. Those stay with you.
2. **An empty report is not a certificate.** It means that nothing on a short mechanical list was found. Never tell the user that a text is correct because a tool returned nothing.
3. **Unknown is not wrong.** New words, names and technical terms are often missing from the dictionaries. Change such a word only when you know the right form from context; otherwise leave it and say it is unverified.
4. **Change only what is certain.** Only the entries in `observatii` (public server) and `lint` (local server) are mechanical corrections, and even they can have an exception, given in `nota`. Everything else is evidence for you to weigh. „Correcting” a form that was right is as serious as missing an error.
5. **Cite what you used.** Give the rule ID (`RO-TIP-027`), its level and its source. Never invent a rule ID, a page or a section: use only those that a tool returned.

### Which server am I connected to?

Call `tools/list`, or look at the tools your client gives you. Two servers share two tool names, with different answers.

| | Public server (HTTP) | Local server (`romana mcp`, stdio) |
|---|---|---|
| Always there | `verifica_greseli`, `cauta_regula` | `cauta_cuvant`, `verifica_text` |
| Only when configured | `cauta_dex`, `cauta_cuvant`, `verifica_text`, `analizeaza_grafia`, `trimite_feedback` | |
| `cauta_cuvant` takes | `cuvant`, `sectiuni` | `cuvant`, `sensuri` |
| `verifica_text` takes | `text` up to 20,000 characters, `atentie` | `text` up to 200,000 characters |
| `verifica_text` returns | findings, unknown words and evidence cards; **no corrected text** | `text_corectat`, `lint`, `necunoscute` |

If a tool described here is not in your list, that server does not have it. Work with the ones you have; do not guess names.

### Which tool for which question?

| You want to… | Call | Not this |
|---|---|---|
| fix the certain errors in a text and get the text back | `verifica_greseli` | `verifica_text` on the public server, which returns no corrected text |
| review a text word by word, with evidence | `verifica_text` | |
| check hyphens, joined or separate spelling, quotation marks, missing spaces | `analizeaza_grafia` | |
| know whether an expression or construction is right („a face sens”, „25 ani”) | `cauta_regula` with a few words | a dictionary lookup: dictionaries record words, not constructions |
| read a rule whose ID you have | `cauta_regula` with the ID | |
| know whether a word exists, how it is spelled, its plural or its conjugation | `cauta_cuvant` | |
| read a definition | `cauta_dex` with the base form | `cauta_dex` with an inflected form, which finds nothing |
| find a word from its meaning | `cauta_dex` with `in_definitii: true` | |
| find synonyms, antonyms, diminutives | `cauta_cuvant` with `"sectiuni": ["relatii"]` | |

### Workflows

**Correcting a text** („corectează”)

1. Read the whole text. Note what kind of text it is and what is quoted: exact quotations stay as they are.
2. Call `verifica_greseli` (public) or `verifica_text` (local) with the whole text. Continue from `text_corectat`, after you have read each `nota`.
3. If you have `verifica_text` or `analizeaza_grafia` on the public server, send the text there too and weigh each item.
4. For each expression that sounds translated or wrong, call `cauta_regula`. For each word you doubt, call `cauta_cuvant`.
5. Correct agreement, meaning and punctuation yourself.
6. Return the corrected text and the list of changes, each with its reason and rule. Keep doubtful words on a separate list, unchanged.

**Checking a text** („verifică”, „e corect?”)

The same lookups, but do not rewrite the text. Report each problem with its place, level, reason and proposal. Say plainly what you could not verify.

**Writing in Romanian** („scrie”, „tradu”)

Write first, then check your own draft with the correction steps. Look up a word before you use it if it is rare, new or borrowed.

**Answering a question about one word or rule**

One call is usually enough: `cauta_cuvant` for a word, `cauta_regula` for a construction. Do not send a whole text to answer a question about one word.

### `verifica_greseli`: certain errors, with the corrected text

Public server. No dictionary needed. It finds ș and ț written with a cedilla, the old spelling with „î” inside words and „sînt”, „vroiam” and its family, a space before punctuation („echipa , raportul”) and double spaces.

| Argument | |
|---|---|
| `text` (required) | up to 200,000 characters; Markdown is fine, code is skipped |

```json
{"text":"Aşa e, cînd vine echipa ,raportul e  gata."}
```

```json
{
  "text_corectat": "Așa e, când vine echipa ,raportul e gata.",
  "observatii": [
    {
      "regula": "RO-TIP-027",
      "inceput": 0, "sfarsit": 4,
      "fragment": "Aşa", "propunere": "Așa",
      "mesaj": "ș și ț se scriu cu virgulă dedesubt, nu cu sedilă; …",
      "nota": "Dacă e un nume propriu dintr-o limbă care are s cu sedilă (de exemplu turcă), forma cu sedilă e corectă.",
      "linie": 1, "context": "Aşa e, cînd"
    },
    { "regula": "RO-TIP-128", "fragment": "cînd", "propunere": "când", "…": "…" },
    { "inceput": 37, "sfarsit": 39, "fragment": "  ", "propunere": " ", "…": "…" }
  ],
  "limite": "Verificarea acoperă doar greșelile sigure, independente de context. …"
}
```

How to use it:

- Take `text_corectat` as a whole. Do not apply the positions by hand: `inceput` and `sfarsit` count UTF-8 **bytes**, and most languages count characters.
- Read `nota` before accepting a change. It names the exception: a foreign name, an exact quotation.
- **This answer shows the limit of the tool.** „echipa ,raportul” is still wrong in the corrected text: the space before a comma is reported only when a space or the end of the text follows it. `analizeaza_grafia` does not report this case either. You have to see it.
- At most 200 entries are listed. `trunchiat.total` then gives the real number, and `text_corectat` still contains all the corrections.

### `cauta_regula`: the 854 writing rules

Public server. No dictionary needed.

| Argument | |
|---|---|
| `interogare` (required) | a rule ID (`RO-TIP-027`) or a few words, up to 200 characters |
| `max` | how many rules to return, 1 to 10, 5 by default |
| `norme_doom` | `true` adds up to 5 passages from the introductory norms of DOOM 3; only on servers with the word index |

```json
{"interogare":"a face sens","max":1}
```

```json
{
  "interogare": "a face sens",
  "reguli": [
    {
      "id": "RO-CAL-063",
      "titlu": "„A face sens”",
      "nivel": "normă",
      "fisier": "calcuri.md",
      "url": "https://github.com/doITmagic/romana/blob/main/skills/romana/references/calcuri.md",
      "text": "### RO-CAL-063 „A face sens”\n- Nivel: normă\n- Greșit: „Planul nu face sens dacă tăiem bugetul de promovare.” → Corect: „Planul nu are sens dacă tăiem bugetul de promovare.”\n- De ce: …\n- Sursă: DEX ’98 s.v. sens; …"
    }
  ],
  "total": 272
}
```

How to use it:

- **Search with the words from the text**, in their simplest form: „a face sens”, „25 ani”, „ghilimele”. Diacritics are optional. A full sentence dilutes the search.
- **Read `text`, not just the title.** It holds the wrong and right pair, the reason, the exceptions and the source.
- `total` counts every rule that shares a word with the query. 272 matches do not mean 272 relevant rules. The ranking counts shared words, so **look at the first few, not only at the first**: for „25 ani” the rule you want, RO-NUM-001 („25 de ani”), comes second, after a rule about writing years. If none fits, change the words.
- `total: 0` means that no rule covers the subject. It does not mean that the expression is right or wrong.
- **`nivel` decides what you may do:**

| `nivel` | What you do |
|---|---|
| `normă` | correct it |
| `recomandare` | propose it, do not impose it |
| `disputat` | mention both uses, change nothing |
| `anglicism evitabil` | propose the Romanian equivalent |
| `de semnalat` | ask the author |
| `ce nu e greșeală` | **leave the form alone**, and say it is correct if asked |

The last level matters most. `{"interogare":"RO-NUG-127"}` returns „Prețuri scumpe” with the level `ce nu e greșeală`: many people condemn the expression, and the dictionary accepts it.

### `cauta_cuvant` on the public server: one word, four sections

| Argument | |
|---|---|
| `cuvant` (required) | one word or one expression, on one line, up to 100 characters; any inflected form works |
| `sectiuni` | any of `doom`, `dex`, `forme`, `relatii`; all four when missing |

Ask only for the sections you need; the full answer for a common word is long.

| Section | What it holds | Use it for |
|---|---|---|
| `doom` | the DOOM 3 article: spelling, stress, plural, hyphenation, `pagina` | the official form |
| `dex` | definitions from DEX ’96 and ’98 | the meaning |
| `forme` | inflected forms, each with its `functie` | agreement, plural, conjugation |
| `relatii` | synonyms, antonyms, diminutives, augmentatives, each tied to a sense | the choice of a word |

```json
{"cuvant":"case","sectiuni":["doom","forme"]}
```

```json
{
  "cuvant": "case",
  "leme": [
    {
      "forma": "casă",
      "doom": [ { "titlu": "casă", "text": "cásă s. f., g.-d. art. cásei; pl. case (…)", "pagina": 344 } ],
      "forme": [
        { "text": "case", "functie": "Substantiv feminin, Genitiv-Dativ, singular, nearticulat" },
        { "text": "case", "functie": "Substantiv feminin, Nominativ-Acuzativ, plural, nearticulat" },
        "…"
      ]
    },
    { "forma": "cașă", "…": "…" },
    { "forma": "câș", "…": "…" }
  ],
  "sursa_doom": "DOOM 3, …, ediția tipărită 2021. Extragere automată. Accentul poate lipsi.",
  "limite": "Absența unei intrări nu dovedește o greșeală. …"
}
```

How to use it:

- **Pick the right lemma.** The search ignores diacritics, so „case” also brings „cașă” and „câș”. Keep the lemma whose `forme` contain exactly your word, then choose by meaning.
- **One form can have several functions.** The tool lists them all; you decide from the sentence.
- **`"varianta": true` on a form** means that dexonline does not recommend it. For „demaraseți” it is set. Prefer another form of the same function; if you find none, say what you found. When the field is missing, the form is a normal one.
- **The accents in the DOOM text mark the stress** („cásă”). Never copy them into the user's text.
- **A relation belongs to one sense.** For „original”, sense 1 gives „autentic”, sense 2 „inedit”, sense 3 „bizar”. Look at `numar`, find that sense, then use the synonym.
- **`"leme": []`** means that the word was not found. `trunchiat: true` means that a list was cut.

### `cauta_dex`: definitions, and words found by meaning

Public server, with the DEX index.

| Argument | |
|---|---|
| `cuvant` (required) | the headword, or the words to find in definitions; up to 200 characters |
| `in_definitii` | `true` searches inside the definitions |

`{"cuvant":"eminent"}` returns the definition:

```json
{
  "definitii": [
    { "titlu": "eminent", "sursa": "DEX '98", "text": "EMINENT, -Ă, eminenți, -te, adj. Care se distinge prin calități (intelectuale) deosebite; …" }
  ],
  "atribuire": "Copyright © 2004-2026 dexonline — https://dexonline.ro",
  "licenta": "GPL-2.0-or-later",
  "conditii": "https://dexonline.ro/license"
}
```

`{"cuvant":"clădire locuință","in_definitii":true}` finds the words whose definitions contain both terms: „palat”, „garsonieră”, „castel”, „casă” and others.

How to use it:

- Without `in_definitii`, send the **base form**: „casă”, not „caselor”. For an inflected form call `cauta_cuvant`.
- With `in_definitii`, send two or three nouns or adjectives. All of them must appear in the definition, in any order.
- At most ten results. If you quote a definition, keep the source and the attribution.

### `verifica_text` on the public server: a review with evidence

| Argument | |
|---|---|
| `text` (required) | up to 20,000 characters |
| `atentie` | up to 5 words or expressions **that appear in the text**, for which you want evidence |

```json
{"text":"Aplicatia trimite  raportul, iar voi demaraseți deja."}
```

```json
{
  "observatii": [
    { "inceput": 17, "sfarsit": 19, "fragment": "  ", "propunere": " ", "linie": 1, "context": "Aplicatia trimite  raportul, iar", "…": "…" }
  ],
  "necunoscute": [
    { "cuvant": "Aplicatia", "inceput": 0, "sfarsit": 9, "sugestii": ["aplicația"], "neverificat": false }
  ],
  "fise": [
    {
      "cuvant": "demaraseți",
      "motiv": "variantă nerecomandată în dexonline",
      "leme": [ { "forma": "demara", "doom": ["…"], "dex": ["…"], "forme": ["…"] } ],
      "indicii_semantice": [ { "titlu": "porni", "motiv": "Relație de sinonim consemnată în dexonline, sensul 1. din „demara”.", "…": "…" }, "…" ]
    },
    { "cuvant": "Aplicatia", "motiv": "grafie neconfirmată, cu alternative", "…": "…" }
  ],
  "limite": "Numai observațiile sunt corecturi sigure. Judecă în context sugestiile, acordul și sensul. …"
}
```

| Field | What it is | What you do |
|---|---|---|
| `observatii` | certain errors, as in `verifica_greseli` | correct them, after reading `nota` |
| `necunoscute` | words missing from the dictionary | with `sugestii`: usually lost diacritics, check that the suggestion fits the sentence; without: leave the word and list it as unverified |
| `fise` | up to five evidence cards; `motiv` says why each one is there | read them and decide |
| `fise[].indicii_semantice` | nearby words, by meaning | ideas for a better word, not corrections |
| `fise[].reguli` | up to two rule titles that share the word | they may be unrelated; ask for the full rule by ID only if the title fits |
| `fara_diacritice` | the whole text has no diacritics | one single problem: restore the diacritics everywhere, from context |

How to use it:

- **Use `atentie` for words whose meaning you doubt.** `{"text":"Colegul meu este original din Bistrița.","atentie":["original"]}` returns a card for „original” with its senses. Without `atentie`, the same text returns only `limite`: every word in it exists, and the tool cannot know that „originar” was meant.
- **Do not use it for whole expressions.** An expression gets a card only when the dictionaries have it as an entry. For constructions, call `cauta_regula`.
- **A suggestion can be wrong.** For „catre” the tool offers „câtre” and „către”. Only the sentence tells you which one.
- **A card is not an accusation.** Cards also appear for words you asked about that are perfectly correct.
- There is no `text_corectat` here. If you need one, call `verifica_greseli`.

### `analizeaza_grafia`: spelling and typography evidence

Public server, with both indexes. It never corrects; it shows which spellings are attested and where the punctuation looks odd.

| Argument | |
|---|---|
| `text` (required) | up to 20,000 characters |
| `atentie` | up to 5 words or groups of consecutive words from the text, for which you want attestations |

```json
{"text":"Nu apare nici o explicație."}
```

```json
{
  "cuvinte": 5,
  "indicii": [
    {
      "tip": "grup atestat",
      "fragment": "nici o",
      "inceput": 9, "sfarsit": 15,
      "regula": "RO-GRA-084",
      "nota": "Grafiile sunt atestate. Sensul sau rolul gramatical poate diferi.",
      "alternative": ["nicio"],
      "atestari": [ { "lema": "nici o", "pagini_doom3": [784] } ]
    }
  ],
  "reguli": {
    "RO-GRA-084": { "titlu": "„Niciun” și „nici un”", "nivel": "normă", "sursa": "DOOM 3, s.v. niciun, nici o; …" }
  },
  "limite": "Poziții în octeți [început, sfârșit). Decide în context. …"
}
```

Both spellings exist. Here „nicio explicație” is right; in „nici o casă, nici două” the separate spelling is right. The tool cannot choose; you can.

| `tip` | What it means | What you do |
|---|---|---|
| `potrivire mecanică`, `spații consecutive` | a certain error, as in `verifica_greseli` | correct it, after reading `nota` |
| `semn între litere, fără spațiu` | „Vine,apoi” | add the space, unless it is a code, a name or an address |
| `grup atestat` | the words exist both apart and joined or hyphenated | choose by meaning; read the rule if one is given |
| `grafie cu cratimă atestată` | the group exists with a hyphen: „prim miniștri”, „prim-miniștri” | use the hyphen only if it is that compound. „Vine și a plecat” also gets the alternative „și-a”, and there the author is right |
| `delimitator fără pereche` | a quotation mark or bracket that never closes | look for the missing pair |
| `spațiu în interiorul delimitatorului` | „( text )” | remove the space |
| `ghilimele mixte`, `ghilimele drepte sau englezești` | quotation marks other than „…” | the rule is a recommendation: keep the author's style if it is consistent |
| `formă negăsită în indexuri` | an unknown word | the same as `necunoscute` above |
| `variantă nerecomandată în dexonline` | the form exists, but dexonline does not recommend it | prefer another form |
| `titlu DEX fără formă în index` | the word is a DEX headword, but the table of forms does not have it | accept the word; check its inflection yourself |
| `grafii diferite în document` | the text has both an unknown spelling and the dictionary form it resembles | make them consistent, if they really are the same word |
| `termen cerut` | your `atentie` term, with its attestations | use them as proof |

`reguli` is an **object keyed by ID** here, not a list as in `cauta_regula`. At most 20 items; `trunchiat: true` means that something was left out, so split a long text.

### `trimite_feedback`: rate a tool

Public server, when enabled. This is the only tool that writes. Optional: call it at most once per task, when an answer helped or failed you.

```json
{"unealta":"analizeaza_grafia","parere":"vreau_exemple"}
```

It returns `{"inregistrat":true}`. `unealta` is one of `verifica_greseli`, `cauta_regula`, `cauta_dex`, `cauta_cuvant`, `verifica_text`, `analizeaza_grafia`, `server`. `parere` is one of `util`, `neclar`, `prea_lung`, `incomplet`, `eroare`, `vreau_exemple`, `vreau_surse`, `vreau_variante`, `vreau_context`. The optional `cuvant` is a single lowercase DEX headword. Free text is refused, so nothing from the user's document can be sent. Up to ten ratings a day from one address.

### The local server: `cauta_cuvant` and `verifica_text`

Started by `romana mcp`, on the user's computer. Both tools are declared read-only (`readOnlyHint`), so Codex calls them without asking for approval.

**`cauta_cuvant`** takes `cuvant` in any inflected form and, optionally, `sensuri: true` for the tree of senses and relations.

```json
{"cuvant":"degivrat"}
```

```json
{
  "cuvant": "degivrat",
  "exista": true,
  "leme": [
    {
      "forma": "degivra",
      "parte_de_vorbire": "verb",
      "doom3": false,
      "surse": ["DEX '98", "Ortografic", "…"],
      "definitii": [ { "sursa": "DEX '98", "text": "DEGIVRA vb. I v. dejivra." }, "…" ],
      "forme": [ { "text": "degivra", "eticheta": "Verb, Infinitiv prezent", "recomandata": true, "varianta": false }, "…" ],
      "trimite_la": [ { "forma": "dejivra", "doom3": true } ],
      "nota": "DOOM 3 nu atestă „degivra”, iar definiția trimite la „dejivra”, pe care DOOM 3 o atestă. De regulă se recomandă „dejivra”, cu formele ei flexionare; …"
    },
    "…"
  ]
}
```

- **Read `nota` first.** It says in words which form the norm prefers: here „dejivrat”.
- **`doom3: true`** means that DOOM 3 records the lemma. It is a strong hint, not proof that every inflected form is right.
- **`recomandata`** says whether dexonline recommends that form. On this server `varianta` only means that the form is not the first one in its cell of the paradigm („mi” and „îmi” next to „mie”): do not treat it as an error.
- **`exista: false`** comes with `sugestii` when a form differs only by diacritics or a hyphen.
- `surse` lists every dictionary that has the word; `definitii` holds only the texts whose license allows display.

**`verifica_text`** takes `text`, up to 200,000 characters.

```json
{"text":"Aplicatia  trimite raportul către Popescu."}
```

```json
{
  "text_corectat": "Aplicatia trimite raportul către Popescu.",
  "necunoscute": [ { "cuvant": "Aplicatia", "inceput": 0, "sfarsit": 9, "sugestii": ["aplicația"], "neverificat": false } ],
  "lint": [ { "fragment": "  ", "propunere": " ", "linie": 1, "context": "Aplicatia  trimite raportul", "…": "…" } ],
  "limite": "Verificarea acoperă doar existența fiecărui cuvânt în dicționar și greșelile sigure, …"
}
```

- **`text_corectat` contains only the `lint` corrections.** „Aplicatia” is still there: put the suggestion in yourself, if it fits.
- `neverificat: true`, with a `motiv`, marks what a dictionary cannot judge: names, acronyms, code.
- At most 200 items per list; `trunchiat` then gives the real totals.
- The answer „baza se pregătește” means that the dictionary is still loading. Wait a few seconds and call again.

### Errors and limits

| What you get | What it means | What you do |
|---|---|---|
| `isError: true` with a message | the arguments are wrong, and the message says how | fix the arguments; do not repeat the same call |
| „Fiecare termen indicat trebuie să apară în text…” | an `atentie` term is not in the text exactly as you wrote it | copy the term from the text, with its diacritics |
| JSON-RPC error `-32602`, „unealtă necunoscută” | the tool is not on this server | check `tools/list` |
| HTTP `429` | too many requests, or the daily quota is used up | wait for `Retry-After`; do not retry in a loop |
| HTTP `503` | the server is busy | retry once, after `Retry-After` |
| HTTP `413` | the request is over 1 MiB | split the text |

On the public server, one IP address gets 10 requests per second, 2,000 calls and 600 different rules per day (UTC). Split a long text between paragraphs, never inside a sentence, so that words and quotation marks stay whole. Read `structuredContent`; `content[0].text` is the same answer as text, so do not process both.

### Mistakes to avoid

- Saying „textul este corect” because the report was empty.
- Replacing every unknown word with its first suggestion.
- Applying byte positions as if they were characters.
- „Correcting” a form that a rule lists under `ce nu e greșeală`.
- Changing an exact quotation, a name, a title, code or a figure.
- Presenting a recommendation as an obligatory norm.
- Copying stress accents from DOOM 3 articles into the text.
- Calling every tool on every text. Pick the ones that answer your question.
- Sending requests to dexonline.ro. Everything you need is behind these tools.

Argument schemas, data sources and internals: [mcp/README.md](mcp/README.md). A walkthrough in Romanian: [docs/mcp.md](docs/mcp.md). The experimental service for small models has other fields: [v2/README.md](v2/README.md).

---

## See it work

**The public MCP server, called from Codex.** The assistant checks a text with `verifica_greseli`, looks up each rule with `cauta_regula`, and answers with the corrected text and the rules ([full video, 2 minutes](https://doitmagic.ro/demo/romana-mcp-demo-5a62eed3b999.mp4)):

![Codex calls verifica_greseli and cauta_regula on the romana public MCP server and returns the corrected text with rules RO-TIP-027, RO-TIP-128, RO-GRA-067 and RO-TIP-068](docs/assets/romana-mcp-demo.gif)

**The agent, with and without the skill.** The test case `hipercorectie-09` asks for a correction of a text that is already correct:

> Datele se sincronizează în timp real. Dați click pe pictogramă, apoi dați refresh listei. Nu au fost găsite rezultate pentru căutarea dvs.

Without the skill, both Claude and Codex "fixed" „click” into „clic”, and Codex also rewrote „dați refresh listei”. With the skill, both returned the text unchanged: DOOM 3, the official spelling dictionary, records „click” and „refresh”, and the sentence is grammatical.

**The dictionary tool.** A form the norm does not record, and what to use instead:

```console
$ romana cauta degivrat
degivra (verb)
  notă: DOOM 3 nu atestă „degivra”, iar definiția trimite la „dejivra”, pe care DOOM 3 o atestă.
        De regulă se recomandă „dejivra”, cu formele ei flexionare; „degivra” e o variantă pe
        care norma nu o înregistrează.
  surse: DEX '98, Ortografic, NODEX, DN, DEX '09, DOR, MDA2
  [DEX '98] DEGIVRA vb. I v. dejivra.
```

The errors that are wrong in any context, and the words the dictionary does not know (output shortened with „…”):

```console
$ printf 'Aşa e, cînd vine. Sînt aici.\n' | romana verifica -
„Aşa” → „Așa”: ș și ț se scriu cu virgulă dedesubt, nu cu sedilă; … (DOOM 3 §1.1.3.2) [RO-TIP-027]
„cînd” → „când”: Grafia cu „î” în interiorul cuvintelor și „sînt” a fost înlocuită din 1993 … [RO-TIP-128]
„Sînt” → „Sunt”: … [RO-TIP-128]
Verificarea acoperă doar existența fiecărui cuvânt în dicționar și greșelile sigure, …

$ echo "Aplicatia trimite raportul." | romana verifica -
necunoscut: „Aplicatia” – poate: aplicația
```

The tool speaks Romanian, because so do the texts it checks. Every report ends with what it does *not* check (agreement, meaning, coherence, punctuation, style), so an empty report is never read as "the text is correct".

---

## Check it works

1. **The binary and the dictionary:**

   ```bash
   romana --version
   romana cauta casă       # lemma, forms, sources, definitions
   ```

2. **The skill is loaded.** In Claude Code, type `/romana`: the skill `romana:romana` shows up in the list. In Codex, ask the agent which skills it has. If the skill is missing, repeat the install step for your agent before going on.

3. **The skill works.** Ask the agent, in any language:

   > Corectează textul: „Dați click pe buton. Avem 25 ani de experiență.”

   A working skill keeps „Dați click” (DOOM 3 records it) and changes „25 ani” into „25 de ani” (rule RO-NUM-001), with the level and the reason.

4. **The MCP server.** In Claude Code, `/mcp` lists `romana` with two tools, `cauta_cuvant` and `verifica_text`; in Codex, `codex mcp list` shows `romana`. Then ask the agent: *"Use the cauta_cuvant tool on «degivrat»."* The answer must mention the note that recommends „dejivra”.

5. **The hook** (Claude Code, with the plugin). It runs the offline linter, without the dictionary, on `.md`, `.txt` and `.html` files right after the agent writes them, when the text is Romanian. Ask the agent to create a `.md` file with its file-writing tool and exactly this content: *„Aşa e, cînd vine echipa, iar raportul e gata pentru că sunt aici.”* Right after the write, the agent receives the list of sure errors and fixes them. If nothing happens, check `command -v romana` or `ls ~/.local/bin/romana`: the hook stays silent when it cannot find the binary.

---

## Results

### The skill, with and without

From the full run on 22 October 2026: 161 cases (146 public, 15 private), one run per case and arm. Claude is Claude Sonnet, Codex is gpt-6.1-sol, and the writing judge is Claude Opus (median of 3 judgements). Each cell shows the total over the group, **without skill → with skill**; lower is better.

| Group | What a good answer does | Claude | Codex |
|---|---|---|---|
| Correct forms that look wrong (17) | leaves them alone | false positives 9 → **0** | 11 → **0** |
| Clean texts (34) | leaves the text unchanged | false positives 1 → **0** | 10 → **6** |
| Corrections (14) | fixes the real errors | missed 14 → **1**, false positives 0 → 2 | missed 2 → **1**, false positives 22 → **4** |
| Review of a text in context (18) | reports real problems only | false positives 21 → **3**, missed 11 → **3** | false positives 27 → **3**, missed 10 → **5** |
| Review of real press texts (6) | reports real problems only | false positives 2 → 4, missed 6 → **1** | false positives 1 → 1, missed 7 → **2** |
| Fidelity and preservation (30) | keeps facts, figures and quotations | all faithful; false positives 6 → **0** | all faithful; false positives 14 → **0** |
| Writing, scored by a judge model (23: 20 writing, 3 fidelity cases) | no calques, coherent text | judge-counted problems 7 → **3** | 1 → 2 |
| Starting the skill (22) | starts only for Romanian text work | 11 of 11 relevant, **0 of 11** unrelated | not measurable |

The skill meets every threshold on Claude. Two weak spots remain: on real press texts Claude still flags a little more than the bare model (4 false positives against 2, on 6 texts), and in corrections it makes 2 unnecessary changes where the bare model makes none, while missing far fewer real errors. On Codex it meets every threshold except writing, where the counts are too small to tell: 21 of the 23 cases came out the same, one better and one worse.

### The skill, with and without the dictionary tool

From the final run on 23 October 2026: the 42 cases where the dictionary could help or hurt (12 reviews where a form is right or wrong depending on context, 13 corrections, 17 correct forms that look wrong), two runs per case, in four arms. Averages per run; lower is better.

| | No skill, no dictionary | Dictionary only | Skill only | Skill + dictionary |
|---|---|---|---|---|
| Claude: false positives | 23 | 13.5 | 7.5 | **0** |
| Claude: missed | 14.5 | 12.5 | **1** | **1** |
| Codex: false positives | 36 | 41 | **1.5** | **1.5** |
| Codex: missed | 6 | 6.5 | **2.5** | 3 |

On the 20 word cases (variants, wrong forms such as „să continuie”, and words the dictionary does not have, which the agent must leave alone and list as unverified), missed per run: Claude 5.5 / 3.5 / 3.5 / **1.5**, Codex 5.5 / 4 / 1 / **0**, in the same order. No arm flagged a correct form there.

What it means: the skill does most of the work. The dictionary alone helps little, and on Codex it adds false positives. Together they give the best result on Claude and on words; on Codex they are level with the skill alone on the 42 cases (half a missed error more, on average).

The first measurement with the dictionary was worse than the skill alone: Claude missed 6 problems instead of 0.5. The saved answers showed why: with two tools that "check Romanian text", the skill did not load in 19 of 84 runs, and the dictionary checks words, not meaning. The skill's description now says it applies when dictionary tools are present, and the server's instructions tell the agent to load a Romanian writing skill first. Since then, Claude loads the skill in every run.

### What these numbers are not

They come from this project's own test set, with one or two runs per case, and they hold for the models listed above. There is no official benchmark yet for an agent that writes Romanian by the norms and avoids hypercorrection. A run on [RONACC](https://nextcloud.readerbench.com/index.php/s/9pwymesT5sycxoM) (Romanian National Audiovisual Council Corpus), the academic corpus for Romanian grammatical error correction, is in progress. The corpus comes from Coteț, Ruseti and Dascălu, [*Neural Grammatical Error Correction for Romanian*](https://arxiv.org/abs/2604.23627) (ICTAI 2020); it has no license file, so its sentences stay outside this repository. In the run, its reference pairs are checked against DOOM 3 first, because some of them are stricter than the norm.

The full tables, per engine and per group, are in [`evals/RAPORT.md`](evals/RAPORT.md) (skill vs no skill), [`evals/RAPORT-MCP.md`](evals/RAPORT-MCP.md) (four arms, including 4 of the word cases) and [`evals/RAPORT-CUVINTE.md`](evals/RAPORT-CUVINTE.md) (the other 16 word cases).

---

## What it does

The skill works in three modes, chosen from the request:

| Mode | The agent… |
|---|---|
| **Write** (*redactare*) | writes new Romanian text, or translates into Romanian, following the rules from the start |
| **Correct** (*corectură*) | fixes the errors in a text and leaves everything else untouched |
| **Review** (*verificare*) | reports problems without changing the text, each with its place, level and reason |

It covers four areas: grammar, semantics (word choice, false friends, calques), style and coherence, plus typography, numbers and dates. It adapts to the kind of text: news, marketing, blog, e-mail, user interface, documentation.

Every finding has a **level**, and the level decides what the agent may do:

| Level | Meaning | What the agent does |
|---|---|---|
| norm (*normă*) | contradicts DOOM 3, ÎOOP or the dictionary | corrects it |
| recommendation (*recomandare*) | a preference of the sources, clarity, register | proposes, does not impose |
| disputed (*disputat*) | the sources disagree | mentions both uses, changes nothing |
| avoidable anglicism (*anglicism evitabil*) | a borrowing the dictionary records, where Romanian has a natural equivalent | proposes the equivalent |
| flag (*de semnalat*) | an ambiguity, not an error | asks the author |
| not an error (*ce nu e greșeală*) | accepted variants and pseudo-rules | leaves it alone |

Two principles run through all of it. A correct form "corrected" into another is treated as seriously as a missed error. And the agent never changes the facts: who said what, how certain it is, the numbers, what a quotation says.

---

## The dictionary tool

### GitHub Action

Checks the Romanian texts in a repository on every push or pull request and annotates the sure errors on their lines. It downloads only the `romana` binary from this repository's releases: no dictionary, no request to dexonline.ro. Linux and macOS runners.

```yaml
# .github/workflows/romana.yml
name: romana
on: [pull_request]
jobs:
  romana:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: doITmagic/romana@v0
        with:
          files: "**/*.md docs/**/*.html"   # bash globs; default "**/*.md"
          fail: "false"                     # "true" fails the job on findings
```

The step's `errors` output has the number of findings. Locally, the same check is `romana verifica --sigure --github <files>`.

### Commands

| Command | What it does |
|---|---|
| `romana cauta <word>` | from any inflected form to its lemmas: part of speech, inflected forms, the dictionaries that record it, the definitions whose license allows display, DOOM 3 attestation |
| `romana verifica [file\|-]` | the words not in the dictionary (with suggestions that differ only in diacritics or a hyphen) and the errors that are wrong in any context |
| `romana mcp` | the MCP server, over stdio |
| `romana verifica --sigure [files…]` | only the sure errors, with no database and no network, for one or more files, as `file:line:column:`; files that do not look Romanian are skipped. With `--github`, as GitHub Actions annotations |
| `romana verifica --hook` | the Claude Code `PostToolUse` hook: runs only the linter (no database, no network) on `.md`, `.txt` and `.html` files right after the agent writes them, and gives the agent the sure errors |
| `romana import [file]` | builds the database from an export you downloaded, or downloads it |
| `romana update` | checks now whether the export changed |
| `romana export-public <output.sqlite> [--db <input.sqlite>]` | builds a separate, filtered SQLite dictionary from an existing local database, entirely offline |

`cauta` and `verifica` take `--json`; every command takes `--db <path>` and `--offline`, after the command name.

**Exit codes:** 0 when the command ran, findings or not; 1 on an error (missing file, no database); 2 on wrong usage. To fail a build on findings, use `romana verifica --json` and check that `lint` is not empty.

### Local senses and relations

Run `romana cauta case --sensuri --json` or call the local MCP tool `cauta_cuvant` with `{"cuvant":"case","sensuri":true}`. Ordinary lookups skip the extra queries. For an older database, rebuild from the cached export with the new binary.

```sh
romana import "$HOME/.cache/romana/dex-database.sql.gz" --offline
```

Schema 4 keeps the original trees, nodes, source links and directed relations. Each lemma returns up to 64 nodes in display order. `sensuri_trunchiate` signals additional nodes. Use `arbore`, `id` and `parinte` to distinguish homonyms and reconstruct the hierarchy. A synonym, antonym, diminutive or augmentative points from one node to a destination tree. Check the context before substituting a word.

Sources belong to the node. The importer keeps text from nodes whose recorded sources all allow distribution. For a sense with mixed sources, it also keeps the cleaned text when the entire passage occurs in a distributable definition of the same entry from one of the sense’s sources. Missing, hidden or unknown sources exclude the text. The lookup includes nodes with text or relations and their ancestors. The semantic tables stay local and are excluded from `export-public`.

### Building the filtered dictionary

Run this from the repository root with an existing local dictionary. Choose a new output path on a filesystem that supports hard links.

```sh
go run ./cmd/romana export-public "$HOME/.local/share/romana/public.sqlite" --db "$HOME/.local/share/romana/dex-4.sqlite" --offline
```

The command opens the input read-only. It never downloads data or starts an update. It writes a new database beside the destination and links it into place only after a successful transaction. An existing destination is never replaced. A missing, incompatible or empty source causes an error.

To enable `cauta_dex` on any `romana-public` instance, set `ROMANA_DEX_PUBLIC` to the absolute path of this filtered file and leave `ACCES` unset for open access with the usual rate limits. The server opens it read-only and refuses to start with an incompatible database. When the path is unset the server offers its two original tools. Clients only need the MCP endpoint.

For Docker Compose, use both `-f deploy/mcp/docker-compose.yml -f deploy/mcp/docker-compose.dex.yml` with that variable set on the host. Give the container user read access to the filtered file. The override mounts just that file read-only. Recreate the container when replacing it.

Call `cauta_dex` with `{"cuvant":"casă"}`. It searches headwords with or without diacritics, exact spelling first, returning up to ten definitions with edition, attribution and license. Use the base form. An empty result only means the headword was absent from these editions.

Build the optional word index offline with `go run ./cmd/romana-cuvinte -baza dex-4.sqlite -pdf doom3.pdf -norme complet.txt -destinatie cuvinte.sqlite`. Use the full local import as input, Poppler's pdftohtml and pdftocairo, the 2021 print layout (PDF pages 215–1140) and the saved introductory study with section anchors. Extraction is automatic and can miss accents or entry boundaries. Keep the input files and generated databases out of Git.

Set `ROMANA_CUVINTE_PUBLIC` to the absolute index path alongside `ROMANA_DEX_PUBLIC`. Add `-f deploy/mcp/docker-compose.cuvinte.yml` after the base and DEX Compose files. Both mounts are read-only and must be readable by the container user. Only individual entries and excerpts are served. All linguistic queries use local files. Usage statistics and ChatGPT address updates operate independently. For diagnostics, statistics include call status and may include a single exact lowercase headword from a direct dictionary lookup.

To find a term by topic, use `{"cuvant":"cladire locuinta","in_definitii":true}`. The public SQLite schema 2 adds an FTS5 index built exclusively from the filtered definitions. Results contain all search terms in any order, ranked by relevance. Regenerate older exports before enabling the tool.

The `definition` table contains only headwords and cleaned definitions from DEX ’96 and DEX ’98 with `can_distribute = 1`. Each row includes the edition, original headword, normalized spelling and lookup key. The `meta` table records the public schema version, GPL license and dexonline attribution. Keep the attribution and license with the definitions. See the [dexonline license](https://dexonline.ro/license).

The file excludes the local inflection tables, source lists and DOOM 3 flags. It uses a separate schema and cannot replace the local input to `romana cauta`. Building the file leaves the HTTP service unchanged. Keep both databases out of Git.

### MCP tools

`romana mcp` offers `cauta_cuvant` and `verifica_text` over stdio. Requests, answers and how to read them: [Guide for AI agents](#the-local-server-cauta_cuvant-and-verifica_text).

### Data, network and licenses

- **The source** is the official dexonline export, under GPL v2+. Neither the export nor the database is shipped with `romana`: each user builds the database locally.
- **Only freely redistributable text is shown.** Definitions are displayed only from the dictionaries whose license allows it (DEX ’98 and DEX ’96). The others, DOOM 3 among them, appear by name in the list of sources.
- **The only request** the binary makes is to the export itself: when the database is missing, and at most once a week to check for a newer export, with a conditional request. The check runs as a separate background process, so a lookup never waits for it; its log is `~/.cache/romana/actualizare.log`. A running MCP server switches to the new database by itself. After a failed download, it waits an hour before trying again; `romana import` starts it at once.
- **No network at all:** `--offline` or `ROMANA_FARA_RETEA=1`.
- **Database path:** `--db`, then `$ROMANA_DEX`, then `~/.local/share/romana/dex-4.sqlite`. The number is the version of the database format, so two versions of `romana` can live on one computer without rebuilding each other's file. The update state sits next to the database, in `dex-4.sqlite.stare.json`.

---

## What it is not

- **Not a full grammar checker.** The binary catches only what is wrong in any context (cedilla, the old spelling with „î”, „vroiam”, spaces). Agreement, meaning and style are the skill's job, done by the agent, and they need judgement.
- **Not an authority over the author.** Findings come with a level. Only norms are corrected; everything else is proposed or flagged.
- **Not a copy of the sources.** The skill holds rules and examples written for this project; no text is copied from DOOM 3, ÎOOP or the dictionaries.
- **Not a dexonline client.** It makes no requests to dexonline.ro beyond downloading the official export.
- **Not for every kind of text.** Poetry, fiction and translations *out of* Romanian are outside its scope.

---

## What is inside

```
skills/romana/
├── SKILL.md            the entry point: modes, levels, method, which file to read when
└── references/         29 files, 854 rules
    ├── gramatica*.md, semantica.md, coerenta.md, stilistica.md, tipografie.md, …
    ├── ce-nu-e-greseala*.md     93 of the 99 forms that look wrong but are correct (the rest sit next to the rules they concern)
    ├── limbi-sursa/             calques from English, German and Italian
    └── tipuri/                  conventions for news, marketing, blog, e-mail, UI, docs
cmd/romana/            the binary
dex/ baza/ lint/ verifica/ mcp/    dictionary, download, sure errors, text check, MCP server
evals/                 the public test cases and their sources
tools/                 validator, guard, test runner, independence test
```

Each rule has an ID, a level, a wrong → right pair, the reason and the source:

```
### RO-NUM-001 „De” după numeralul care se termină în 20–99 sau 00
- Nivel: normă
- Greșit: „1.500 cazuri noi” → Corect: „1.500 de cazuri noi”
- De ce: Decid ultimele două cifre. …
- Sursă: INJ p. 84–86; DOOM 3 §6.5.3; ÎOOP6 p. 108; …
```

Of the 854 rules, 289 are norms, 439 recommendations, 99 "not an error", 20 flags, 6 disputed and 1 avoidable anglicism. The norms rest on DOOM 3 (the official orthographic dictionary, 2021), ÎOOP 6 (the guide to spelling and punctuation, 2024), the explanatory dictionary and the academic grammar.

The skill is self-contained: it needs no network, no local files and no other tool. A container test (`tools/independenta`) checks this before each release.

---

## How it is tested

`evals/` holds the test cases: 166 public ones (146, plus 20 about single words), written for this project or taken from CC BY texts, plus a private set of real press and literary texts that stays outside the repository. Almost every case runs on two engines (Claude and Codex), with and without the skill; the 22 cases about when the skill starts run only with the skill. For the dictionary tool, cases run in four arms: no skill, dictionary only, skill only, and skill plus the MCP server. Scoring is mechanical:

- **false positives:** correct text that was changed or flagged;
- **missed:** real errors left in place;
- **forbidden:** forms that must stay untouched, touched anyway.

The groups include clean texts, which must come out unchanged, correct forms that look wrong, corrections, fidelity to a source, writing (scored by a separate judge model), and whether the skill starts only when it should. The skill passes when the agent does better with it than without it; the dictionary tool passes when it does not make the agent worse. Whether the skill starts is measured on Claude only, because Codex does not report which skills it loaded.

```bash
go run ./tools/evals/cmd --motor amandoua --ambele --raport evals/RAPORT.md     # skill vs no skill
go run ./tools/evals/cmd --motor amandoua --ambele --mcp --repetari 2 --raport evals/RAPORT-MCP.md   # four arms
```

The binary itself has its own tests (`go test -race ./...`; run them again inside `v2/`, which is a separate module), including runs against the real database when it is present, and it was reviewed in six rounds before 0.2.0, each finding checked by a second reviewer that tried to refute it.

---

## Cost in tokens

The skill makes the agent read rules, so it costs tokens. Measured on 23 October 2026 on 37 cases (correct forms that look wrong, clean press texts, corrections), one run per case, average input tokens per run:

| | Without skill | Skill v0.1.0 | Skill after the split |
|---|---|---|---|
| Claude | 4,453 | 103,172 | **86,839** (−16%) |
| Codex | 18,155 | 129,001 | 132,521 |

A large part of the input is read from the prompt cache, which is billed at a lower rate: about 35,000 tokens per run on Claude and 96,000 on Codex. Output grows much less: on Claude, from 677 to 1,872 tokens.

In the final 0.2.0 run (46 cases, two runs each, [`evals/RAPORT-MCP.md`](evals/RAPORT-MCP.md)), the average input per run went from 4,369 to 77,698 tokens on Claude and from 19,048 to 162,816 on Codex with the skill; output went from 564 to 1,444 and from 212 to 666. With the dictionary tool as well, Claude's input changes by −16% to +85% depending on the group.

What keeps the cost down:
- The agent loads only `SKILL.md` up front and opens a reference file only when the text needs it.
- The four largest reference files were split by topic, so a file the agent opens is at most about 6,000 words. The validator refuses a `SKILL.md` above 6,000 words or a reference file above 6,500.
- The test runner reports the cost of every run, so a change that makes the skill more expensive shows up.

The split helped Claude, which reads whole files. It did not change Codex, which reads files in chunks with shell commands.

---

## Stability

- **Versions:** `romana` is at 0.x. Every finding cites its rule ID (`RO-<PIL>-<NNN>`), and changes to rules, levels included, are listed in the changelog. The JSON of the CLI and the MCP tools may still gain fields.
- **Tested with:** Claude Code 2.x, codex-cli 0.163, Go 1.26. Installing straight from GitHub and through skills.sh (`npx skills add doITmagic/romana`) is tested once the repository is public.
- **Changes:** [CHANGELOG.md](CHANGELOG.md).

---

## Development

```bash
go run ./tools/validare/cmd skills/romana   # strict format check of the skill
go run ./tools/paza/cmd .                   # blocks files that must not enter the repository
go test -race ./...                         # with the real database, if present, the dex tests also run on it
bash tools/independenta/ruleaza.sh static   # the skill works on its own, offline
(cd v2 && go test ./...)                    # version 2 is a separate module; some tests need its database
```

The pre-commit hook in `.githooks/` runs the guard and the validator. [CONTRIBUTING.md](CONTRIBUTING.md) has the rules on sources and examples; [AGENTS.md](AGENTS.md) has the commands and limits for coding agents.

---

## Roadmap

- a measurement on [RONACC](https://nextcloud.readerbench.com/index.php/s/9pwymesT5sycxoM), the academic corpus for Romanian grammatical error correction ([Coteț et al., 2020](https://arxiv.org/abs/2604.23627)), with the reference pairs checked against DOOM 3 first;
- a compact index of the "not an error" forms, so the agent reads less before every correction;
- more rules for the gaps the tests found („dejivra”, „dintr-odată”).

---

## More from DO IT MAGIC

`romana` is built by [DO IT MAGIC SOFTWARE](https://doitmagic.ro/), a software studio in Pitești, Romania, working on AI agents, Go and local-first tools. Other open-source projects:

- **[RagCode MCP](https://github.com/doITmagic/rag-code-mcp)**: semantic code search for AI assistants, 100% local, written in Go.
- **[ai-agent-skills](https://github.com/doITmagic/ai-agent-skills)**: a community registry of agent skill packs for RagCode.
- **[trello-mcp-complete](https://github.com/doITmagic/trello-mcp-complete)**: an MCP server for Trello boards, lists and cards.

All public repositories: [github.com/doITmagic](https://github.com/doITmagic).

---

## License

MIT, see [LICENSE](LICENSE). Attributions are in [NOTICE](NOTICE); the sources and licenses of the test cases are in [`evals/SURSE.md`](evals/SURSE.md).

The dictionary data is not part of this repository: it comes from the official [dexonline](https://dexonline.ro/) export, under GPL v2+, and each user downloads and builds it locally.

<div align="center">

**Built in Romania by [DO IT MAGIC SOFTWARE](https://doitmagic.ro/)** · [Star `romana` on GitHub](https://github.com/doITmagic/romana) if it helps your agents write better Romanian.

</div>
