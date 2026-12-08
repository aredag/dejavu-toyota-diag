"""Create the Portable package checksum manifest."""
import hashlib
import json
from pathlib import Path


root = Path(__file__).resolve().parents[1] / "Portable"
manifest = root / "manifest.json"
entries = {
    path.relative_to(root).as_posix(): hashlib.sha256(path.read_bytes()).hexdigest()
    for path in sorted(root.rglob("*"))
    if path.is_file() and path != manifest
}
manifest.write_text(json.dumps(entries, indent=2) + "\n", encoding="utf-8")
print(f"Wrote {len(entries)} Portable checksums to {manifest}")
