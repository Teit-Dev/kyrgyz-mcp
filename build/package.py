"""Packs morphology/ and dictionary/ into packages/*.zip and prints checksums."""
import hashlib, zipfile
from pathlib import Path

FILES = {
    "morphology": ["README.md", "COPYING", "AUTHORS", "analyser.att.gz", "generator.att.gz"],
    "dictionary": ["README.md", "entries.jsonl.gz", "translations.jsonl.gz"],
}
Path("packages").mkdir(exist_ok=True)
for name, files in FILES.items():
    out = Path("packages") / f"{name}.zip"
    with zipfile.ZipFile(out, "w", zipfile.ZIP_DEFLATED) as z:
        for f in files:
            info = zipfile.ZipInfo(f, (2026, 12, 22, 0, 0, 0))
            info.compress_type = zipfile.ZIP_DEFLATED
            info.external_attr = 0o644 << 16
            z.writestr(info, (Path(name) / f).read_bytes())
    print(hashlib.sha256(out.read_bytes()).hexdigest(), out.stat().st_size, out)
