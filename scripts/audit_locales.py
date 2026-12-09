"""Fail when rendered Russian UI strings are missing from a locale dictionary."""
import json
import re
import sys
from pathlib import Path


capture = json.loads(Path(sys.argv[1]).read_text(encoding="utf-8"))
locale = json.loads(Path(sys.argv[2]).read_text(encoding="utf-8"))
english_screens = {screen: values for screen, values in capture.items()
                   if not screen.startswith("ru:")}
missing = sorted({value for screen, values in english_screens.items() for value in values
                  if re.search(r"[А-Яа-яЁё]", value)
                  and not isinstance(locale.get(value), str)})
if missing:
    print(f"{len(missing)} rendered strings are missing from the locale:")
    print("\n".join(missing))
    raise SystemExit(1)

english_cyrillic = sorted((screen, value) for screen, values in capture.items()
                          if screen.startswith("en:") for value in values
                          if re.search(r"[А-Яа-яЁё]", value))
if english_cyrillic:
    print("Russian text remains visible in English screens:")
    print("\n".join(f"{screen}: {value}" for screen, value in english_cyrillic))
    raise SystemExit(1)

ru_path = Path(sys.argv[2]).with_name("ru.json")
ru_locale = json.loads(ru_path.read_text(encoding="utf-8")) if ru_path.exists() else {}
app_dir = Path(sys.argv[2]).resolve().parent.parent
localized_calls = re.compile(r"appLocale\.t\(\s*(['\"])(.*?)\1\)", re.DOTALL)
dialog_keys = set()
for source in [*app_dir.glob("*.js"), *app_dir.glob("*.html")]:
    dialog_keys.update(match.group(2) for match in localized_calls.finditer(source.read_text(encoding="utf-8")))
missing_dialogs = sorted(key for key in dialog_keys
                         if not isinstance(locale.get(key), str)
                         or not isinstance(ru_locale.get(key), str)
                         or re.search(r"[А-Яа-яЁё]", locale.get(key, "")))
if missing_dialogs:
    print("Localized native-dialog keys are missing or untranslated:")
    print("\n".join(missing_dialogs))
    raise SystemExit(1)

print(f"Locale audit passed: {sum(map(len, capture.values()))} values across {len(capture)} locale/screen pairs; no Russian text in English screens; {len(dialog_keys)} native-dialog strings mapped.")
