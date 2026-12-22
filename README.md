[![Kyrgyz MCP: the Kyrgyz language for Claude, ChatGPT and other AI. The pattern is a shyrdak, a Kyrgyz felt carpet, made of the letters Ң, Ү and Ө](docs/kyrgyz-mcp-en.jpg)](https://kyrgyz-mcp.teit.dev/en/)

# Kyrgyz MCP

**English** · [Кыргызча](README.ky.md) · [Русский](README.ru.md)

Open tools for the Kyrgyz language (кыргыз тили): an MCP server for AI clients and plain Go packages. Try it and see how to install it: [kyrgyz-mcp.teit.dev](https://kyrgyz-mcp.teit.dev/en/). By [TEIT DEV](https://teit.dev), Bishkek.

Language models often guess at Kyrgyz spelling, word forms and numerals. These tools follow rules and dictionaries, so the result can be checked, and an unknown word is reported as unknown. The server runs on your computer: no keys, no telemetry, no text in the logs. Only your AI client sees the texts, as it does in any chat.

> A native speaker has reviewed a part of the numbers and times. Word forms come from Apertium and have been checked against annotated texts, not word by word. We added about 1 400 dictionary pairs for the most frequent words, marked `teit.dev`; a native speaker has not reviewed them yet. Tell us about mistakes.

## Tools

| Tool | What it does | Example |
|---|---|---|
| `ky_transliterate` | Cyrillic ↔ Latin in the scheme you choose | Ысык-Көл → `Ysyk-Köl` |
| `ky_normalize` | Fixes Latin letters inside Cyrillic words, wrong variants of ө, ү, ң, invisible characters, spaces; restores ө, ү, ң on request | `Taлаc` → Талас |
| `ky_number_to_words` | Cardinals, ordinals, decimals, som and tyiyn | 1500 → бир миң беш жүз |
| `ky_date_to_words` | Dates in six cases and times, in digits or words | 2027-03-21 → 2027-жылдын 21-марты |
| `ky_detect_language` | ky, ru, kk, uz, en and the share of each in mixed text |  |
| `ky_analyze`\* | Dictionary form, part of speech, case, number, tense, person | китебимден → китеп |
| `ky_inflect`\* | Any form of a word, or the whole table | китеп → китептерге |
| `ky_spellcheck`\* | Finds misspelled words and suggests corrections | онугуу → өнүгүү |
| `ky_dictionary`\* | Kyrgyz ↔ Russian, English; about 17 000 words and phrases | боштондук → freedom |

\* Needs the [language data](#language-data).

Resources: `kyrgyz://alphabet`, `kyrgyz://transliteration`, `kyrgyz://cases`. Prompts: `proofread_kyrgyz`, `check_kyrgyz_translation`.

### Choices are yours

| Option | Default | Also available |
|---|---|---|
| Latin scheme | `bgn_pcgn` | `common_turkic`, `passport` (ICAO Doc 9303, for tickets and forms) |
| 1500 in words | бир миң беш жүз | `omit_one`: миң беш жүз |
| Dates | `numeric` | `words`: эки миң жыйырма жетинчи жылдын жыйырма биринчи марты |
| 09:05 in words | саат тогуз беш мүнөт | `spoken`: саат тогуздан беш мүнөт өттү |

Kyrgyz has no official Latin alphabet; every scheme here is unofficial. Latin to Cyrillic is a best guess, and each uncertain place is listed in `ambiguities`.

## Install

**Claude Desktop.** Download `kyrgyz-mcp.mcpb` from the [releases page](https://github.com/Teit-Dev/kyrgyz-mcp/releases) and open it with a double click, then confirm the installation. The language data are downloaded on the first start.

**Program.** Take the archive for your system from the [releases page](https://github.com/Teit-Dev/kyrgyz-mcp/releases), or use [Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/Teit-Dev/kyrgyz-mcp/cmd/kyrgyz-mcp@v1.0.0
```

From a clone of the repository: `go install ./cmd/kyrgyz-mcp`. After `go install` the program is in `$(go env GOPATH)/bin`. On Windows write its path with forward slashes: `C:/Tools/kyrgyz-mcp.exe`. On macOS a program downloaded with a browser is blocked at first. Allow it with `xattr -d com.apple.quarantine kyrgyz-mcp`.

**Claude Code**

```sh
claude mcp add --scope user kyrgyz -- /full/path/to/kyrgyz-mcp
```

**Codex**, in `~/.codex/config.toml`:

```toml
[mcp_servers.kyrgyz]
command = "/full/path/to/kyrgyz-mcp"
```

**ChatGPT** desktop app: Settings → MCP servers → add a server of type STDIO with the same path, save, press Restart.

**Cursor** and other clients with a JSON config:

```json
{
  "mcpServers": {
    "kyrgyz": { "command": "/full/path/to/kyrgyz-mcp" }
  }
}
```

**Local models.** In [LM Studio](https://lmstudio.ai) add the same JSON to `mcp.json`. Ollama runs models but does not connect to MCP servers itself: use a client that works with both, such as Goose, Open WebUI or Codex (`codex --oss`). Choose a model that can call tools.

### Language data

Four tools need data with licenses of their own, so the data are installed separately (1.3 MB). In the unpacked folder type `./kyrgyz-mcp data install`, on Windows `.\kyrgyz-mcp.exe data install`; if the program is in PATH:

```sh
kyrgyz-mcp data install
```

| Package | For | Source | License |
|---|---|---|---|
| `morphology` | analysis, inflection, spelling | [Apertium Kyrgyz](https://github.com/apertium/apertium-kir) | GPL-3.0 |
| `dictionary` | dictionary | English and Russian Wiktionary, extracted by [kaikki.org](https://kaikki.org); titles of the Kyrgyz Wikipedia | CC BY-SA 4.0 |

`kyrgyz-mcp data` shows what is installed and where. The packages and their sources are on the [`data`](https://github.com/Teit-Dev/kyrgyz-mcp/tree/data) branch.

### Docker

```sh
docker run --rm -v kyrgyz-data:/data ghcr.io/teit-dev/kyrgyz-mcp:1.0.0 data install
docker run --rm -i -v kyrgyz-data:/data ghcr.io/teit-dev/kyrgyz-mcp:1.0.0
```

### Your own server

Put the tools on your server to use them on a phone or to share them with a team. Texts then pass through that server; it does not write them to logs.

```sh
docker run -d --restart unless-stopped --name kyrgyz-mcp \
  -p 127.0.0.1:8080:8080 -v kyrgyz-data:/data \
  -e KYRGYZ_MCP_AUTO_DATA=true -e KYRGYZ_MCP_TOKEN=A_LONG_RANDOM_TOKEN \
  ghcr.io/teit-dev/kyrgyz-mcp:1.0.0 serve --addr 0.0.0.0:8080 --rate 0
```

The server needs a domain and HTTPS. With [Caddy](https://caddyserver.com) the whole `Caddyfile` is:

```
mcp.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

In Claude open [Connectors](https://claude.ai/customize/connectors) → Add custom connector, give `https://mcp.example.com/mcp`, choose API key and `Authorization: Bearer`, and paste the token. The connector then works in the Claude apps on a phone too. ChatGPT accepts only OAuth or no sign-in, so it cannot use a server with this token.

Without Docker: `kyrgyz-mcp serve --addr 127.0.0.1:8080`. The endpoint is `/mcp` (Streamable HTTP), the health check is `/healthz`. `--rate` limits the requests per IP address (120 per minute by default). Behind a proxy all clients share one address, so the example turns the limit off and relies on the token. `kyrgyz-mcp serve -h` lists the flags.

## Quality

Measured on 22 December 2026 with this version of the code and data (`internal/quality`).

| What | Result |
|---|---|
| Words of web texts that the morphology knows (MADLAD-400, 174 million words) | 94.3% |
| Words of edited texts that the morphology knows (TueCL / KTMU); these texts were not used to add words | 96.8% / 94.9% |
| Correct dictionary form among the readings, for known words ([UD Kyrgyz-TueCL](https://github.com/UniversalDependencies/UD_Kyrgyz-TueCL) / [KTMU](https://github.com/UniversalDependencies/UD_Kyrgyz-KTMU)) | 97.5% / 87.5% |
| о, у, н typed for ө, ү, ң: the first suggestion is right | 99.5% |
| One random typo in a word: the first suggestion is right / among five | 84.8% / 95.6% |
| Words of edited texts wrongly or rightly reported as errors (TueCL / KTMU) | 0.6% / 0.4% |

Typos were made artificially in frequent words. Typos that turn a word into another real word (5–8%) are not counted; of these only the common ones with ө, ү, ң are pointed out, such as учун for үчүн.

## Go packages

`translit`, `normalize`, `numwords`, `datewords`, `langid`, `wordfreq`, `spell`, `morph` and `dict` work without MCP:

```go
s, err := numwords.Cardinal(1500, numwords.Options{}) // бир миң беш жүз
l := translit.ToLatin("Ысык-Көл", translit.BGN)       // Ysyk-Köl
```

## Contributing

Corrections from native speakers matter most. Expected results are plain tables in [`testdata/`](testdata): change a line there and open a pull request, no Go needed. Branch from `main`, one feature per branch, and run `go vet ./... && go test ./...`.

## License

Code: [Apache-2.0](LICENSE). Reference sets in `testdata/`: CC BY 4.0. The data packages have their own licenses. Sources: [NOTICE](NOTICE).
