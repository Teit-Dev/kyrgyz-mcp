# kyrgyz-mcp

**English** · [Русский](README.ru.md)

Open tools for the Kyrgyz language (кыргыз тили), as an MCP server for AI clients and as plain Go packages. By [TEIT DEV](https://teit.dev), Bishkek.

Language models often guess at Kyrgyz numerals, case endings and romanization. These tools follow fixed rules, so the result can be checked. Everything runs locally: no keys, no telemetry, no text in the logs.

> Early version. The reference sets in `testdata/` have been only partly reviewed by a native speaker.

## Tools

| Tool | What it does | Example |
|---|---|---|
| `ky_transliterate` | Cyrillic ↔ Latin in the scheme you choose | Ысык-Көл → `Ysyk-Köl` |
| `ky_normalize` | Fixes Latin letters inside Cyrillic words, wrong variants of ө, ү, ң, invisible characters, spaces | `Taлаc` → Талас |
| `ky_number_to_words` | Cardinals, ordinals, decimals, som and tyiyn | 1500 → бир миң беш жүз |
| `ky_date_to_words` | Dates in six cases and times, in digits or words | 2027-03-21 → 2027-жылдын 21-марты |
| `ky_detect_language` | ky, ru, kk, uz, en and the share of each in mixed text | |

Resources: `kyrgyz://alphabet`, `kyrgyz://transliteration`, `kyrgyz://cases`.

### Choices are yours

| Option | Default | Also available |
|---|---|---|
| Latin scheme | `bgn_pcgn` | `common_turkic`, `passport` (ICAO Doc 9303, for tickets and forms) |
| 1500 in words | бир миң беш жүз | `omit_one`: миң беш жүз |
| Dates | `numeric` | `words`: эки миң жыйырма жетинчи жылдын жыйырма биринчи марты |
| 09:05 in words | саат тогуз беш мүнөт | `spoken`: саат тогуздан беш мүнөт өттү |

Kyrgyz has no official Latin alphabet; every scheme here is unofficial. Latin to Cyrillic is a best guess, and each uncertain place is listed in `ambiguities`.

## Install

Needs [Go](https://go.dev/dl/) 1.26 or newer:

```sh
go install github.com/Teit-Dev/kyrgyz-mcp/cmd/kyrgyz-mcp@latest
```

From a clone of the repository: `go install ./cmd/kyrgyz-mcp`. The program goes to `$(go env GOPATH)/bin`.

**Claude Code**

```sh
claude mcp add kyrgyz -- "$(go env GOPATH)/bin/kyrgyz-mcp"
```

**Codex**, in `~/.codex/config.toml`:

```toml
[mcp_servers.kyrgyz]
command = "/full/path/to/kyrgyz-mcp"
```

**Claude Desktop, Cursor** and other clients with a JSON config:

```json
{
  "mcpServers": {
    "kyrgyz": { "command": "/full/path/to/kyrgyz-mcp" }
  }
}
```

### HTTP

```sh
kyrgyz-mcp serve --addr 127.0.0.1:8080
```

The endpoint is `/mcp` (Streamable HTTP), the health check is `/healthz`. Set `KYRGYZ_MCP_TOKEN` to require a bearer token, and `--rate` to change the limit per IP address. `kyrgyz-mcp serve -h` lists the flags.

## Go packages

`translit`, `normalize`, `numwords`, `datewords` and `langid` work without MCP:

```go
s, err := numwords.Cardinal(1500, numwords.Options{}) // бир миң беш жүз
l := translit.ToLatin("Ысык-Көл", translit.BGN)       // Ysyk-Köl
```

## Contributing

Corrections from native speakers matter most. Expected results are plain tables in [`testdata/`](testdata): change a line there and open a pull request, no Go needed. Branch from `main`, one feature per branch, and run `go vet ./... && go test ./...`.

## License

Code: [Apache-2.0](LICENSE). Reference sets in `testdata/`: CC BY 4.0. Sources: [NOTICE](NOTICE).
