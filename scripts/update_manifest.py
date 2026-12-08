"""Create the Portable package checksum manifest."""
import hashlib
import json
import sys
from pathlib import Path


root = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else Path(__file__).resolve().parents[1] / "Portable"
manifest = root / "manifest.json"
entries = {
    path.relative_to(root).as_posix(): hashlib.sha256(path.read_bytes()).hexdigest()
    for path in sorted(root.rglob("*"))
    if path.is_file() and path != manifest and (
        path.relative_to(root).as_posix() in {
            "MyToyotaDiagnostics.exe", "README.txt", "data/catalog/vehicle-profile.json",
            "data/catalog/.gitkeep", "logs/.gitkeep", "recordings/.gitkeep",
        }
    )
}
manifest.write_text(json.dumps(entries, indent=2) + "\n", encoding="utf-8")
print(f"Wrote {len(entries)} Portable checksums to {manifest}")
