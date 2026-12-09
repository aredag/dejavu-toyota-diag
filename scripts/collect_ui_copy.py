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
                def collect_hover_help(locale: str, screen: str):
                    targets = evaluate("""(() => [...document.querySelectorAll('button,input:not([type=hidden]),select,summary')].filter(el=>el.getClientRects().length).map((el,index)=>({index,label:el.id||el.textContent.trim()||el.getAttribute('aria-label')||el.placeholder||el.tagName})))()""") or []
                    for target in targets:
                        evaluate(f"""(()=>{{const e=document.querySelectorAll('button,input:not([type=hidden]),select,summary')[{target['index']}];if(e){{e.dispatchEvent(new PointerEvent('pointerover',{{bubbles:true}}));clearTimeout(helpTimer);const raw=describeControl(e);const h=e.id?appLocale.text('help.'+e.id,raw):raw;let f='';if(e.matches('.ecu-tile'))f=appLocale.text('help.openECU','Open this ECU card to view its available information.');else if(e.matches('button'))f=appLocale.text('help.button','Click to perform this action.')+(e.textContent.trim()?' ('+e.textContent.trim()+')':'');else if(e.matches('select'))f=appLocale.text('help.select','Choose an option from this list.');else if(e.matches('summary'))f=appLocale.text('help.summary','Expand or collapse this section.');else if(e.matches('input[type=checkbox]'))f=appLocale.text('help.checkbox','Enable or disable this option.');else if(e.matches('input'))f=appLocale.text('help.input','Enter a value or search using this field.');controlHelp.textContent=appLocale.getLanguage()==='en'&&/[А-Яа-яЁё]/.test(h)?(f||appLocale.text('help.translationMissing','English help is not available for this control yet.')):h;controlHelp.hidden=false}}}})()""")
                        time.sleep(.03)
                        tip=evaluate("!document.querySelector('#controlHelp')?.hidden ? document.querySelector('#controlHelp').textContent.trim() : ''")
                        if tip: result[f"{locale}:{screen}:hover:{target['label']}"]=[tip]
                        evaluate(f"""(()=>{{const e=document.querySelectorAll('button,input:not([type=hidden]),select,summary')[{target['index']}];e?.dispatchEvent(new PointerEvent('pointerout',{{bubbles:true,relatedTarget:document.body}}))}})()""")
                for locale in ("en", "ru"):
                    evaluate(f"appLocale.setLanguage({json.dumps(locale)})")
                    for index, tab in enumerate(tabs):
                        evaluate(f"document.querySelectorAll('#nav button')[{index}].click()")
                        time.sleep(.05)
                        result[f"{locale}:{tab['name']}"]=rendered_values()
                        collect_hover_help(locale,tab['name'])
                        if tab['name']=="Car blocks":
                            deadline=time.monotonic()+10
                            while time.monotonic()<deadline and not evaluate("document.querySelectorAll('#ecuTiles .ecu-tile').length"):
                                time.sleep(.1)
                            evaluate("Array.from(document.querySelectorAll('#ecuTiles .ecu-tile')).find(b=>/Engine/i.test(b.textContent))?.click()")
                            deadline=time.monotonic()+5
                            while time.monotonic()<deadline and evaluate("document.querySelector('#ecuDetails h3')?.textContent !== 'Engine'"):
                                time.sleep(.1)
                            time.sleep(.05)
                            result[f"{locale}:{tab['name']}:Engine card"]=rendered_values()
                            collect_hover_help(locale,f"{tab['name']}:Engine card")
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
