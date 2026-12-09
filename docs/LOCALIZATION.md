# Adding a language

The interface language is kept separate from diagnostic logic:

- `src/cmd/app/locales/index.json` lists available language codes and their native names.
- `src/cmd/app/locales/en.json` is the default English dictionary.
- `src/cmd/app/locales/ru.json` restores the original Russian interface text.
- Keys are the original Russian UI strings; values are translated strings. Unknown strings stay in the source language so a partial translation never hides information.
- `src/cmd/app/locale.js` applies a dictionary to visible text nodes and common accessible attributes. It watches newly rendered content, so screens can continue to build from the existing Go and JavaScript code.
- Custom delayed hover help is assigned through `appLocale.t()` because its text is placed into a tooltip element after the localization observer has already run. Add every tooltip source string to all locale dictionaries.
- Native browser dialogs such as `confirm()` do not exist in the DOM and cannot be translated by the observer. Wrap their original Russian phrase in `appLocale.t("...")` and add the same key to every locale dictionary. Do not pass raw Russian text directly to `alert`, `confirm`, or `prompt`.
- `api/ui-layout` persists the selected language beside the existing UI layout setting. English is used when no preference exists.

To add a language, create `src/cmd/app/locales/<code>.json` and add the code and its native name to `src/cmd/app/locales/index.json`. The Settings list and the `api/ui-layout` validator read from these embedded assets; no diagnostic code needs to change. Keep technical names, protocol identifiers, units, and sample values intact. Never translate data returned by an ECU or alter diagnostic commands as part of localization.

For a completeness audit, collect rendered strings, common tooltip/accessibility attributes, and the delayed hover help on the Engine ECU card in both English and Russian using `scripts/collect_ui_copy.py`. `scripts/audit_locales.py` fails if Russian text remains visible in English screens or if native dialog keys are missing from either dictionary. Edge smoke tests exercise the Engine hover tooltip and dialog text after switching languages. A translation change must not alter the `data-tab` identifiers or API payloads.
