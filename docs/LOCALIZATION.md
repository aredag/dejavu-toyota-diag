# Localization architecture

## Language packs

- `src/cmd/app/locales/index.json` maps locale codes to native display names. English (`en`) is the required fallback and default; additional packs can be registered using a lowercase two-letter code or a language plus uppercase region, such as `de` or `pt-BR`.
- Each registered locale must have a matching `locales/<code>.json` file. Settings builds its selector from the index. The Go API accepts a language only when its locale file is embedded in the app.
- Keep each JSON file valid UTF-8 and use a flat key/value object. `scripts/audit_locales.py` checks the rendered English interface and all explicit locale calls.

## Stable keys for new strings

Use stable namespaced IDs for new UI strings and native dialogs. For example:

```js
appLocale.text("dialog.exitConfirm", "Завершить приложение и отключить VCI?")
```

Add `dialog.exitConfirm` to every supported pack. `appLocale.text(id, fallback)` returns the active pack value or the source fallback. IDs should describe the UI context, not encode the current English or Russian wording. Keep dynamic vehicle values, ECU data, protocol bytes, and API fields outside translation dictionaries unless they are fixed UI labels.

Existing screens still use Russian source text as legacy translation keys. `appLocale.t(text)` and the DOM observer keep these screens working during gradual migration. New code should use stable IDs; do not mass-rewrite mature screens without covering the rendering paths and checking data labels.

Hover help uses the stable `help.<element-id>` key when a control has an ID. Keep a Russian source fallback in `describeControl`, add the matching `help.<id>` values to every locale pack, and let the audit enforce coverage for every ID it observes. Controls without IDs should use a semantic `help.*` key or a contextual label-based description; the English audit rejects generic or Russian hover output.

## Render paths

`locale.js` translates DOM text and `title`, `placeholder`, and `aria-label` attributes, including newly inserted content. Custom delayed hover help is created after the observer has seen its source node, so its strings must be routed through a locale key or assigned via `appLocale.text`. When the language changes, an open help bubble is refreshed immediately.

Native browser dialogs are outside the DOM. Always use `appLocale.text("dialog.*", fallback)` for `confirm`, `alert`, and `prompt` content. Never add diagnostic data from an ECU to a UI translation key.

The selected language is saved by `api/ui-layout`; absent or invalid settings fall back to English. Changing locale must not alter `data-tab` values, API payloads, identifiers from the vehicle, or diagnostic commands.

## Verification

Run the rendered-copy collector and audit against the Portable EXE:

```powershell
python scripts/collect_ui_copy.py Portable/MyToyotaDiagnostics.exe "C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe" scripts/ui-copy.json
python scripts/audit_locales.py scripts/ui-copy.json src/cmd/app/locales/en.json
```

The collector visits each screen in both locales and hovers every visible button, input, select, and disclosure summary, including the selected Engine ECU card. The audit rejects Cyrillic text in English and missing stable keys used by the application. The application provides control-type-specific English fallback help for legacy hints that have not yet received a full translation. `scripts/smoke_ui.py` covers dialog localization and the Engine tooltip switching language while visible.

When adding a locale: add its native name to `index.json`, copy the complete English dictionary as a starting point to `locales/<code>.json`, translate UI values, and run the collector, audit, API smoke, and Edge smoke. No Go code change is required when the locale code matches the accepted format and its JSON is embedded by the existing wildcard.
