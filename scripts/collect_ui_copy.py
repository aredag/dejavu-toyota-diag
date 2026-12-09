"""Collect rendered UI strings for localization work from an isolated profile."""
import json
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.request import urlopen

from websockets.sync.client import connect


def collect(exe: Path, edge: Path) -> dict[str, list[str]]:
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as temporary:
        root = Path(temporary)
        app = subprocess.Popen([str(exe), "-no-browser", "-data-root", str(root / "data")],
                               stdout=subprocess.PIPE, text=True)
        browser = None
        try:
            url = app.stdout.readline().strip()
            browser = subprocess.Popen([str(edge), "--headless=new", "--remote-debugging-port=0",
                                        "--no-first-run", "--disable-background-networking",
                                        "--user-data-dir=" + str(root / "edge"), url],
                                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            active_port = root / "edge/DevToolsActivePort"
            until = time.monotonic() + 15
            while not active_port.exists() and time.monotonic() < until:
                time.sleep(.1)
            port = active_port.read_text().splitlines()[0]
            page = next(x for x in json.load(urlopen(f"http://127.0.0.1:{port}/json/list"))
                        if x["type"] == "page")
            with connect(page["webSocketDebuggerUrl"], open_timeout=10) as ws:
                sequence = 0

                def evaluate(expression: str):
                    nonlocal sequence
                    sequence += 1
                    ws.send(json.dumps({"id": sequence, "method": "Runtime.evaluate",
                                        "params": {"expression": expression,
                                                   "returnByValue": True,
                                                   "awaitPromise": True}}))
                    while True:
                        message = json.loads(ws.recv(timeout=10))
                        if message.get("id") == sequence:
                            if "exceptionDetails" in message.get("result", {}):
                                raise RuntimeError(message["result"]["exceptionDetails"])
                            return message["result"].get("result", {}).get("value")

                until = time.monotonic() + 15
                while time.monotonic() < until and not evaluate("document.querySelectorAll('#nav button').length"):
                    time.sleep(.1)
                tabs = evaluate("Array.from(document.querySelectorAll('#nav button')).map(b=>({name:b.querySelector('.nav-label')?.textContent||b.title}))") or []
                result = {}
                def rendered_values():
                    return evaluate("""(() => {
                      const values = new Set();
                      const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
                      while (walker.nextNode()) { if(walker.currentNode.parentElement?.closest('script,style')) continue; const value = walker.currentNode.nodeValue.trim(); if (value) values.add(value); }
                      document.querySelectorAll('body [placeholder],body [title],body [aria-label],body button,body option,label,summary').forEach(el=>{
                        for (const key of ['placeholder','title','aria-label']) if(el.getAttribute(key)) values.add(key+': '+el.getAttribute(key).trim());
                        if(['BUTTON','OPTION'].includes(el.tagName) && el.textContent.trim()) values.add(el.textContent.trim());
                      });
                      return [...values];
                    })()""") or []
                for locale in ("en", "ru"):
                    evaluate(f"appLocale.setLanguage({json.dumps(locale)})")
                    for index, tab in enumerate(tabs):
                        evaluate(f"document.querySelectorAll('#nav button')[{index}].click()")
                        time.sleep(.05)
                        result[f"{locale}:{tab['name']}"] = rendered_values()
                        if tab["name"] == "Car blocks":
                            deadline = time.monotonic() + 10
                            while time.monotonic() < deadline and not evaluate("document.querySelectorAll('#ecuTiles .ecu-tile').length"):
                                time.sleep(.1)
                            evaluate("Array.from(document.querySelectorAll('#ecuTiles .ecu-tile')).find(b=>/Engine/i.test(b.textContent))?.click()")
                            deadline = time.monotonic() + 5
                            while time.monotonic() < deadline and evaluate("document.querySelector('#ecuDetails h3')?.textContent !== 'Engine'"):
                                time.sleep(.1)
                            time.sleep(.05)
                            result[f"{locale}:{tab['name']}:Engine card"] = rendered_values()
                            targets = evaluate("""(() => {
                              const engine = [...document.querySelectorAll('#ecuTiles .ecu-tile')].find(b=>/Engine/i.test(b.textContent));
                              return [engine,...document.querySelectorAll('#ecuDetails button,#ecuDetails input:not([type=hidden]),#ecuDetails select,#ecuDetails summary')].filter(Boolean).map((el,i)=>({index:i,label:el.textContent.trim()||el.getAttribute('aria-label')||el.id}));
                            })()""") or []
                            for target in targets:
                                evaluate(f"""(()=>{{const all=[...document.querySelectorAll('#ecuTiles .ecu-tile'),...document.querySelectorAll('#ecuDetails button,#ecuDetails input:not([type=hidden]),#ecuDetails select,#ecuDetails summary')];all[{target['index']}].dispatchEvent(new PointerEvent('pointerover',{{bubbles:true}}))}})()""")
                                time.sleep(.65)
                                tip = evaluate("!document.querySelector('#controlHelp')?.hidden ? document.querySelector('#controlHelp').textContent.trim() : ''")
                                if tip:
                                    result[f"{locale}:{tab['name']}:Engine hover:{target['label']}"] = [tip]
                                evaluate(f"""(()=>{{const all=[...document.querySelectorAll('#ecuTiles .ecu-tile'),...document.querySelectorAll('#ecuDetails button,#ecuDetails input:not([type=hidden]),#ecuDetails select,#ecuDetails summary')];all[{target['index']}].dispatchEvent(new PointerEvent('pointerout',{{bubbles:true,relatedTarget:document.body}}))}})()""")
                return result
        finally:
            if browser:
                browser.terminate()
                browser.wait(timeout=5)
            app.terminate()
            app.wait(timeout=5)


if __name__ == "__main__":
    output = collect(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
    Path(sys.argv[3]).write_text(json.dumps(output, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Collected {sum(map(len, output.values()))} rendered values across {len(output)} screens")
