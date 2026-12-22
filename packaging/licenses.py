"""Collects the licenses of everything linked into the program and the demo.

Usage: python3 packaging/licenses.py   writes THIRD_PARTY_LICENSES
Run it after a change of go.mod.
"""
import os, subprocess
from pathlib import Path

root = Path(__file__).resolve().parent.parent
go = lambda *a, **env: subprocess.run(["go", *a], cwd=root, check=True, capture_output=True, text=True, env={**os.environ, **env}).stdout
found = {"Go standard library and runtime": Path(go("env", "GOROOT").strip())}
for target, goos, arch in (("./cmd/kyrgyz-mcp", "linux", "amd64"), ("./cmd/kyrgyz-mcp", "darwin", "arm64"), ("./cmd/kyrgyz-mcp", "windows", "amd64"), ("./site/wasm", "js", "wasm")):
    out = go("list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}\t{{.Dir}}{{end}}{{end}}", target, GOOS=goos, GOARCH=arch, CGO_ENABLED="0")
    found.update((name, Path(d)) for name, d in (l.split("\t") for l in out.splitlines() if l))
text = "kyrgyz-mcp includes the following software.\n"
for name in sorted(found):
    files = sorted(f for f in found[name].iterdir() if f.is_file() and f.name.upper().startswith(("LICENSE", "NOTICE", "COPYING")))
    if not files:
        raise SystemExit(f"no license in {name}")
    for f in files:
        text += f"\n{'=' * 78}\n{name}: {f.name}\n{'=' * 78}\n\n{f.read_text(encoding='utf8').strip()}\n"
(root / "THIRD_PARTY_LICENSES").write_text(text, encoding="utf8")
print(len(found), "modules")
