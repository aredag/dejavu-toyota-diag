"""Headless Edge smoke for English/Russian UI and offline ISO-TP analysis."""
import json
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.request import urlopen

from websockets.sync.client import connect


def run(exe: Path, edge: Path) -> None:
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as temporary:
        root = Path(temporary)
        profile = root / "data" / "catalog" / "vehicle-profile.json"
        profile.parent.mkdir(parents=True)
        profile.write_text(json.dumps({"manufacturer": "FAW Toyota", "model": "Corolla Cross Hybrid",
                                       "modelYear": 2026, "modelFamily": "MXGH10L-BHXJBC",
                                       "engine": "M20G-FXS", "market": "China", "vin": ""}),
                           encoding="utf-8")
        app = subprocess.Popen([str(exe), "-no-browser", "-data-root", str(root)],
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
                            return message.get("result", {}).get("result", {}).get("value")

                def wait(expression: str):
                    deadline = time.monotonic() + 10
                    while time.monotonic() < deadline:
                        if evaluate(expression):
                            return
                        time.sleep(.1)
                    raise AssertionError((expression, evaluate("document.documentElement.lang"),
                                          evaluate("document.querySelector('#notice')?.textContent"),
                                          evaluate("document.querySelector('#title')?.textContent"),
                                          evaluate("document.querySelector('#content')?.innerText?.slice(0,500)"),
                                          evaluate("Array.from(document.querySelectorAll('#nav .nav-section>span')).map(x=>x.textContent)"),
                                          evaluate("document.body?.innerText?.slice(0,300)")))

                wait("document.querySelectorAll('#nav button').length >= 20")
                wait("document.documentElement.lang === 'en' && document.querySelector('#title')?.textContent === 'Overview'")
                wait("document.querySelector('#vehicleIdentityLabel')?.textContent.includes('manual profile; not vehicle-verified')")
                wait("Array.from(document.querySelectorAll('#nav button')).some(b=>b.textContent==='Settings')")
                evaluate("Array.from(document.querySelectorAll('#nav button')).find(b=>b.textContent==='Settings').click()")
                wait("document.querySelector('#appLanguage')?.value === 'en'")
                wait("document.querySelector('#content')?.textContent.includes('Author: Andrei')")
                wait("Boolean(document.querySelector('#vehicleProfileForm'))")
                wait("document.querySelector('#content')?.textContent.includes('Author: Andrei Cravtov')")
                wait("Boolean(document.querySelector('#adapterTransport'))")
                wait("document.querySelector('#content')?.textContent.includes('manual session metadata only')")
                evaluate("document.querySelector('#adapterTransport').dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))")
                wait("document.querySelector('#controlHelp')?.textContent === 'Label whether the PC connects to the VCI by USB or Bluetooth. This is manual metadata; the active link cannot be detected through J2534.'")
                assert evaluate("!/[А-Яа-яЁё]/.test(document.querySelector('#controlHelp').textContent)") is True
                evaluate("(()=>{document.querySelector('#adapterTransport').value='bluetooth';document.querySelector('#j2534Save').click()})()")
                wait("api('driver-transport').then(v=>v.selected.connectionType==='bluetooth')")
                wait("document.querySelector('#adapterTransport')?.value === 'bluetooth'")
                evaluate("(()=>{document.querySelector('#vehicleModel').value='RAV4 Hybrid';document.querySelector('#vehicleYear').value='2023';document.querySelector('#vehicleFamily').value='XA50';document.querySelector('#vehicleEngine').value='A25A-FXS';document.querySelector('#vehicleMarket').value='North America';document.querySelector('#vehicleProfileForm').requestSubmit()})()")
                wait("document.querySelector('#notice')?.textContent.includes('Direct Toyota routes are blocked')")
                wait("document.querySelector('#vehicleIdentityLabel')?.textContent === 'Vehicle not identified'")
                evaluate("(()=>{document.querySelector('#vehicleManufacturer').value='FAW Toyota';document.querySelector('#vehicleModel').value='Corolla Cross Hybrid';document.querySelector('#vehicleYear').value='2026';document.querySelector('#vehicleFamily').value='MXGH10L-BHXJBC';document.querySelector('#vehicleEngine').value='M20G-FXS';document.querySelector('#vehicleMarket').value='China';document.querySelector('#vehicleProfileForm').requestSubmit()})()")
                wait("document.querySelector('#notice')?.textContent.includes('exact FAW scope matches')")
                wait("document.querySelector('#vehicleIdentityLabel')?.textContent.includes('manual profile; not vehicle-verified')")
                evaluate("(()=>{const s=document.querySelector('#appLanguage');s.value='ru';s.dispatchEvent(new Event('change'))})()")
                wait("document.querySelector('#content')?.textContent.includes('Профиль автомобиля')")
                wait("document.documentElement.lang === 'ru' && document.querySelector('#title')?.textContent === 'Настройки'")
                wait("document.querySelector('#adapterTransport')?.value === 'bluetooth'")
                wait("Array.from(document.querySelector('#adapterTransport').options).some(o=>o.textContent==='Кабель USB')")
                wait("document.querySelector('#vehicleIdentityLabel')?.textContent.includes('автомобиль не подтверждён')")
                evaluate("document.querySelector('#nav button[data-tab=\"15\"]').click()")
                wait("document.querySelector('#title')?.textContent === 'Анализ HEX'")
                wait("Boolean(document.querySelector('#isotpFrames'))")
                evaluate("(()=>{document.querySelector('#isotpFrames').value='7E8,RX,10 0A 62 F1 81 01 02 03\\n7E8,RX,21 04 05 06 07 08 09';document.querySelector('#isotpDecodeButton').click()})()")
                wait("document.querySelector('#isotpResult')?.textContent.includes('62F18101020304050607')")
                evaluate("switchTab('Настройки')")
                wait("Boolean(document.querySelector('#appLanguage'))")
                evaluate("(()=>{const s=document.querySelector('#appLanguage');s.value='en';s.dispatchEvent(new Event('change'))})()")
                wait("document.documentElement.lang === 'en' && document.querySelector('#title')?.textContent === 'Settings'")
                evaluate("document.querySelector('#nav button[data-tab=\"2\"]').click()")
                wait("document.querySelectorAll('#ecuTiles .ecu-tile').length === 23")
                wait("document.querySelector('#ecuBoardCount')?.textContent.includes('23 blocks · test offline catalog')")
                wait("document.querySelector('#ecuTiles').textContent.includes('Catalog · no Health Check data · CAN ✓')")
                wait("Boolean(document.querySelector('#ecuIdentify'))")
                wait("document.documentElement.lang === 'en'")
                evaluate("(()=>{const t=Array.from(document.querySelectorAll('#ecuTiles .ecu-tile')).find(x=>x.textContent.includes('Engine'));t.dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))})()")
                wait("!document.querySelector('#controlHelp')?.hidden && document.querySelector('#controlHelp')?.textContent === \"Shows the selected ECU's status, routes, and saved data.\"")
                assert evaluate("!/[А-Яа-яЁё]/.test(document.querySelector('#controlHelp').textContent)") is True
                evaluate("document.querySelector('#ecuBoardSearch').dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))")
                wait("document.querySelector('#controlHelp')?.textContent === 'Filter ECU cards by name, ECU ID, or CAN address.'")
                assert evaluate("!/[А-Яа-яЁё]/.test(document.querySelector('#controlHelp').textContent)") is True
                evaluate("(()=>{const t=Array.from(document.querySelectorAll('#ecuTiles .ecu-tile')).find(x=>x.textContent.includes('Engine'));t.dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))})()")
                wait("document.querySelector('#controlHelp')?.textContent === \"Shows the selected ECU's status, routes, and saved data.\"")
                evaluate("void appLocale.setLanguage('ru')")
                wait("document.documentElement.lang === 'ru'")
                wait("!document.querySelector('#controlHelp')?.hidden && document.querySelector('#controlHelp')?.textContent === 'Показывает статус, маршруты и сохранённые данные выбранного блока.'")
                evaluate("void appLocale.setLanguage('en')")
                wait("document.documentElement.lang === 'en'")
                wait("!document.querySelector('#controlHelp')?.hidden && document.querySelector('#controlHelp')?.textContent === \"Shows the selected ECU's status, routes, and saved data.\"")
                evaluate("document.querySelector('#controlHelp').hidden=true")
                profile.write_text(json.dumps({"manufacturer": "Toyota", "model": "RAV4 Hybrid",
                                               "modelYear": 2023, "modelFamily": "XA50",
                                               "engine": "A25A-FXS", "market": "North America", "vin": ""}),
                                   encoding="utf-8")
                evaluate("switchTab('Connection Manager')")
                evaluate("document.querySelector('#nav button[data-tab=\"2\"]').click()")
                wait("document.querySelector('#ecuTiles').textContent.includes('route from another profile')")
                wait("!document.querySelector('#ecuIdentify')")
                profile.write_text(json.dumps({"manufacturer": "FAW Toyota", "model": "Corolla Cross Hybrid",
                                               "modelYear": 2026, "modelFamily": "MXGH10L-BHXJBC",
                                               "engine": "M20G-FXS", "market": "China", "vin": ""}),
                                   encoding="utf-8")
                evaluate("switchTab('Connection Manager')")
                evaluate("document.querySelector('#nav button[data-tab=\"2\"]').click()")
                wait("Boolean(document.querySelector('#ecuIdentify'))")
                evaluate("switchTab('Настройки')")
                wait("Boolean(document.querySelector('#appLanguage'))")
                evaluate("(()=>{const s=document.querySelector('#appLanguage');s.value='ru';s.dispatchEvent(new Event('change'))})()")
                wait("document.documentElement.lang === 'ru' && document.querySelector('#title')?.textContent === 'Настройки'")
                evaluate("document.querySelector('#nav button[data-tab=\"2\"]').click()")
                wait("document.querySelector('#ecuBoardCount')?.textContent.includes('тестовый офлайн-каталог')")
                wait("document.querySelector('#ecuTiles').textContent.includes('Каталог · нет данных Health Check')")
                evaluate("switchTab('Настройки')")
                wait("Boolean(document.querySelector('#appLanguage'))")
                evaluate("(()=>{const s=document.querySelector('#appLanguage');s.value='en';s.dispatchEvent(new Event('change'))})()")
                wait("document.documentElement.lang === 'en' && document.querySelector('#title')?.textContent === 'Settings'")
                evaluate('document.querySelector("#nav button[data-tab=\\"26\\"]").click()')
                wait("document.querySelector('#integrationRows')?.textContent.includes('Not bundled: redistribution license not verified')")
                evaluate("switchTab('Connection Manager')")
                wait("document.querySelector('#content')?.textContent.includes('OBD-II Mode 01')")
                wait("Boolean(document.querySelector('#cmIdentify'))")
                wait("document.querySelector('#cmHealth')?.textContent === 'Read-only OBD-II Health Check'")
                evaluate("document.querySelector('#cmHealth').dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))")
                wait("document.querySelector('#controlHelp')?.textContent.includes('one-shot read-only standard OBD-II check') && !/[А-Яа-яЁё]/.test(document.querySelector('#controlHelp').textContent)")
                wait("document.querySelector('#content')?.textContent.includes('candidate only')")
                wait("document.querySelector('#content')?.textContent.includes('VIN')")
                evaluate("switchTab('Toyota Live')")
                wait("document.querySelector('#toyotaScan')?.textContent === 'Scan catalog ECUs'")
                wait("document.querySelector('#toyotaConnection')?.textContent.includes('keeps one J2534 channel open')")
                assert evaluate("(()=>{const old=link;link={state:'Connected',mode:'toyota-scan',recordName:'fixture.jsonl',events:[{event:'connection',message:'Worker started',mode:'toyota-scan'},{event:'toyota_frame',ecu:'Brake Booster',ecuId:466,did:'F181',requestCAN:'0x750',responseCAN:'0x758',requestExt:'0x29',responseExt:'0x29',state:'timeout'}]};updateToyotaLive();const shown=document.querySelector('#toyotaFrames').textContent.includes('0x750 [0x29] → 0x758 [0x29]');link=old;updateToyotaLive();return shown})()") is True
                evaluate("document.querySelector('#toyotaScan').dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))")
                wait("document.querySelector('#controlHelp')?.textContent === 'Sequentially check 23 curated Toyota CAN routes using one read-only F181 identification request per route.'")
                assert evaluate("!/[А-Яа-яЁё]/.test(document.querySelector('#controlHelp').textContent)") is True
                evaluate("void appLocale.setLanguage('ru')")
                wait("document.querySelector('#toyotaScan')?.textContent === 'Сканировать ECU каталога'")
                wait("document.querySelector('#toyotaConnection')?.textContent.includes('оставляет один канал J2534 открытым')")
                evaluate("document.querySelector('#toyotaScan').dispatchEvent(new PointerEvent('pointerover',{bubbles:true}))")
                wait("document.querySelector('#controlHelp')?.textContent === 'Последовательно проверяет 23 маршрута Toyota одним запросом F181 только для чтения на каждый маршрут.'")
                evaluate("void appLocale.setLanguage('en')")
                wait("document.querySelector('#toyotaScan')?.textContent === 'Scan catalog ECUs'")
                evaluate("switchTab('Connection Manager')")
                evaluate("(()=>{window.confirm=(message)=>{window.lastConfirm=message;return false};document.querySelector('#cmIdentify').click()})()")
                wait("window.lastConfirm?.includes('Read OBD-II Mode 09') && !/[А-Яа-яЁё]/.test(window.lastConfirm)")
                wait("document.querySelector('#cmIdentify').title.includes('Separately requests standard Mode 09')")
                assert evaluate("!/[А-Яа-яЁё]/.test(document.querySelector('#cmIdentify').title)") is True
                evaluate("void appLocale.setLanguage('ru')")
                wait("document.querySelector('#cmHealth')?.textContent === 'OBD-II: полная проверка чтением'")
                evaluate("void appLocale.setLanguage('en')")
                wait("document.querySelector('#cmHealth')?.textContent === 'Read-only OBD-II Health Check'")
                evaluate("document.querySelector('#exit').click()")
                wait("window.lastConfirm?.includes('Exit the application') && !/[А-Яа-яЁё]/.test(window.lastConfirm)")
                evaluate("void appLocale.setLanguage('ru')")
                wait("document.documentElement.lang === 'ru'")
                wait("document.querySelector('#cmIdentify').title.includes('Отдельно запрашивает стандартные Mode 09')")
                evaluate("document.querySelector('#cmIdentify').click()")
                wait("window.lastConfirm?.includes('Запросить OBD-II Mode 09')")
                assert evaluate("/[А-Яа-яЁё]/.test(window.lastConfirm)") is True
                evaluate("void appLocale.setLanguage('en')")
                wait("document.querySelector('#cmIdentify').title.includes('Separately requests standard Mode 09')")
                print("Edge smoke: Toyota Live scan button/help in English/Russian, Engine and ECU hints, native confirmations, profile/route gate, ISO-TP, OBD-II and Mode 09 OK")
        finally:
            if browser:
                browser.terminate()
                browser.wait(timeout=5)
            app.terminate()
            app.wait(timeout=5)


if __name__ == "__main__":
    run(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve())
