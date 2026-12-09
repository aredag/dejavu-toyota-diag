"""Fail when rendered Russian UI strings are missing from a locale dictionary."""
import json
import re
import sys
from pathlib import Path
sys.stdout.reconfigure(encoding="utf-8")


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

index_path = Path(sys.argv[2]).with_name("index.json")
language_index = json.loads(index_path.read_text(encoding="utf-8")) if index_path.exists() else {"en": "English"}
app_dir = Path(sys.argv[2]).resolve().parent.parent
localized_calls = re.compile(r"appLocale\.(?:t|text)\(\s*(['\"])([^'\"]*)\1(?:\s*,|\s*\))")
locale_keys = set()
for source in [*app_dir.glob("*.js"), *app_dir.glob("*.html")]:
    source_text = source.read_text(encoding="utf-8")
    locale_keys.update(match.group(2) for match in localized_calls.finditer(source_text))
    help_map = re.search(r"const controlHelpById\s*=\s*\{(.*?)\n\};", source_text, re.DOTALL)
    if help_map:
        locale_keys.update("help." + key for key in re.findall(r"^\s*([A-Za-z_$][\w$]*):", help_map.group(1), re.MULTILINE))
    action_map = re.search(r"const controlHelpByText\s*=\s*\{(.*?)\n\};", source_text, re.DOTALL)
    if action_map:
        locale_keys.update(re.findall(r"\[['\"](help\.[A-Za-z0-9_.-]+)['\"]", action_map.group(1)))
for capture_name in capture:
    if capture_name.startswith("ru:") and ":hover:" in capture_name:
        target = capture_name.split(":hover:", 1)[1]
        if re.fullmatch(r"[a-z][A-Za-z0-9]*", target):
            locale_keys.add("help." + target)
packs = {code: json.loads((Path(sys.argv[2]).parent / f"{code}.json").read_text(encoding="utf-8"))
         for code in language_index}
missing_dialogs = sorted(key for key in locale_keys
                         if any(not isinstance(packs[code].get(key), str) for code in language_index))
untranslated_keys = sorted(key for key in locale_keys
                           if re.search(r"[А-Яа-яЁё]", packs.get("en", {}).get(key, "")))

if missing_dialogs:
    print("Localized explicit locale keys are missing from one or more language packs:")
    print("\n".join(missing_dialogs))
    raise SystemExit(1)
if untranslated_keys:
    print("Explicit locale keys still contain Russian text in English:")
    print("\n".join(untranslated_keys))
    raise SystemExit(1)
generic_help = sorted((name, value) for name, values in capture.items()
                      if name.startswith("en:") and ":hover:" in name
                      for value in values
                      if value.startswith(("Click to perform this action.", "Enter a value or search using this field.",
                                           "Choose an option from this list.", "Enable or disable this option.",
                                           "English help is not available")))
if generic_help:
    print("Stable-ID hover hints still use generic fallback text:")
    print("\n".join(name for name, _ in generic_help))
    raise SystemExit(1)

print(f"Locale audit passed: {sum(map(len, capture.values()))} values across {len(capture)} locale/screen pairs; no Russian text in English screens; {len(locale_keys)} explicit locale keys exist in all language packs.")
