"""Fail when rendered Russian UI strings are missing from a locale dictionary."""
import json
import re
import sys
from pathlib import Path


capture = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
locale = json.loads(Path(sys.argv[2]).read_text(encoding="utf-8"))
missing = sorted({value for screen in capture.values() for value in screen
                  if re.search(r"[А-Яа-яЁё]", value)
                  and not isinstance(locale.get(value), str)})
if missing:
    print(f"{len(missing)} rendered strings are missing from the locale:")
    print("\n".join(missing))
    raise SystemExit(1)
print(f"Locale covers all {sum(map(len, capture.values()))} captured values across {len(capture)} screens.")
