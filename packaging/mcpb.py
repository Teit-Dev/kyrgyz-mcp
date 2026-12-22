"""Packs the binaries built by GoReleaser into an extension for Claude Desktop.

Usage: mcpb.py VERSION [DIST_DIR]   writes DIST_DIR/kyrgyz-mcp.mcpb
"""
import json, sys, zipfile
from pathlib import Path

root = Path(__file__).resolve().parent.parent
version, dist = sys.argv[1], Path(sys.argv[2] if len(sys.argv) > 2 else root / "dist")

wanted = {("darwin", "all"): "kyrgyz-mcp-macos", ("windows", "amd64"): "kyrgyz-mcp.exe", ("linux", "amd64"): "kyrgyz-mcp-linux"}
found = {}
for a in json.loads((dist / "artifacts.json").read_text()):
    name = wanted.get((a.get("goos"), a.get("goarch")))
    if name and a["type"] in ("Binary", "Universal Binary"):
        found[name] = root / a["path"]
if missing := set(wanted.values()) - set(found):
    sys.exit(f"no binaries for {missing}")

manifest = json.loads((root / "packaging/manifest.json").read_text(encoding="utf8"))
manifest["version"] = version
with zipfile.ZipFile(dist / "kyrgyz-mcp.mcpb", "w", zipfile.ZIP_DEFLATED) as z:
    def add(name, body, mode):
        info = zipfile.ZipInfo(name, (2026, 1, 1, 0, 0, 0))
        info.create_system, info.external_attr = 3, (0o100000 | mode) << 16
        info.compress_type = zipfile.ZIP_DEFLATED
        z.writestr(info, body)

    add("manifest.json", json.dumps(manifest, ensure_ascii=False, indent=2), 0o644)
    for f in ("LICENSE", "NOTICE", "THIRD_PARTY_LICENSES"):
        add(f, (root / f).read_bytes(), 0o644)
    add("icon.png", (root / "packaging/icon.png").read_bytes(), 0o644)
    for name, path in found.items():
        add("server/" + name, path.read_bytes(), 0o755)
print(dist / "kyrgyz-mcp.mcpb", (dist / "kyrgyz-mcp.mcpb").stat().st_size)
