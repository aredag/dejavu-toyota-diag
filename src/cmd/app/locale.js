(() => {
  const originals = new WeakMap();
  let language = "en";
  let dictionary = {};
  let languages = { en: "English", ru: "Русский" };

  function translated(original) {
    const value = dictionary[original];
    return typeof value === "string" ? value : original;
  }

  function normalizeDictionary(pack) {
    if (!pack || typeof pack !== "object" || Array.isArray(pack)) {
      throw new Error("A language pack must be a JSON object.");
    }
    return pack;
  }

  function translateText(node) {
    const current = node.nodeValue;
    const state = originals.get(node);
    const original = state && state.last === current ? state.original : current;
    const leading = original.match(/^\s*/)?.[0] || "";
    const trailing = original.match(/\s*$/)?.[0] || "";
    const key = original.trim();
    const value = leading + translated(key) + trailing;
    originals.set(node, { original, last: value });
    if (current !== value) node.nodeValue = value;
  }

  function translateAttributes(element) {
    let values = originals.get(element);
    if (!values || values.nodeType !== 1) {
      values = { nodeType: 1, attrs: new Map() };
      originals.set(element, values);
    }
    for (const name of ["title", "placeholder", "aria-label"]) {
      if (!element.hasAttribute(name)) continue;
      const current = element.getAttribute(name);
      const state = values.attrs.get(name);
      const original = state && state.last === current ? state.original : current;
      const value = translated(original);
      values.attrs.set(name, { original, last: value });
      if (current !== value) element.setAttribute(name, value);
    }
  }

  function apply(root = document) {
    if (!root) return;
    if (root.nodeType === Node.TEXT_NODE) {
      translateText(root);
      return;
    }
    if (root.nodeType === Node.ELEMENT_NODE) translateAttributes(root);
    const walker = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
    while (walker.nextNode()) translateText(walker.currentNode);
    if (root.querySelectorAll) root.querySelectorAll("[title],[placeholder],[aria-label]").forEach(translateAttributes);
  }

  async function setLanguage(value) {
    const next = Object.hasOwn(languages, value) ? value : "en";
    const response = await fetch("locales/" + next + ".json", { cache: "no-store" });
    if (!response.ok) throw new Error("Could not load the selected language pack.");
    dictionary = normalizeDictionary(await response.json());
    language = next;
    document.documentElement.lang = language;
    apply();
    window.refreshControlHelp?.();
    return language;
  }

  async function loadLanguages() {
    const response = await fetch("locales/index.json", { cache: "no-store" });
    if (!response.ok) throw new Error("Could not load the language list.");
    const loaded = await response.json();
    if (!loaded || typeof loaded.en !== "string" ||
        Object.entries(loaded).some(([code, name]) => !/^[a-z]{2}(?:-[A-Z]{2})?$/.test(code) || typeof name !== "string" || !name.trim())) {
      throw new Error("The language list must include English and valid language names.");
    }
    languages = loaded;
  }

  const observer = new MutationObserver(records => {
    for (const record of records) {
      if (record.type === "characterData") translateText(record.target);
      else record.addedNodes.forEach(node => apply(node));
      if (record.type === "attributes") translateAttributes(record.target);
    }
  });
  observer.observe(document.documentElement, {
    subtree: true,
    childList: true,
    characterData: true,
    attributes: true,
    attributeFilter: ["title", "placeholder", "aria-label"]
  });

  window.appLocale = { setLanguage, loadLanguages, getLanguage: () => language,
                       t: key => translated(String(key).trim()),
                       text: (id, fallback = id) => typeof dictionary[String(id)] === "string"
                         ? dictionary[String(id)] : String(fallback),
                       getLanguages: () => ({ ...languages }), apply };
})();
