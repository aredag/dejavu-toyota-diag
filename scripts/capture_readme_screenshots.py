"""Capture sanitized, offline screenshots of the public Portable app for README."""
import base64
import json
import subprocess
import sys
import tempfile
import time
from pathlib import Path
from urllib.request import urlopen

from websockets.sync.client import connect


WIDTH = 1600
HEIGHT = 1100


def run(exe: Path, edge: Path, output: Path) -> None:
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as temporary:
        root = Path(temporary)
        profile = root / "data" / "catalog" / "vehicle-profile.json"
        profile.parent.mkdir(parents=True)
        profile.write_text(json.dumps({
            "manufacturer": "FAW Toyota",
            "model": "Corolla Cross Hybrid",
            "modelYear": 2026,
            "modelFamily": "MXGH10L-BHXJBC",
            "engine": "M20G-FXS",
            "market": "China",
            "vin": "",
        }), encoding="utf-8")

        app = subprocess.Popen([str(exe), "-no-browser", "-data-root", str(root)],
                               stdout=subprocess.PIPE, text=True)
        browser = None
        try:
            url = app.stdout.readline().strip()
            if not url.startswith("http://127.0.0.1:"):
                raise RuntimeError(f"Portable app did not start on loopback: {url!r}")
            browser = subprocess.Popen([
                str(edge), "--headless=new", "--remote-debugging-port=0",
                "--no-first-run", "--disable-background-networking",
                "--user-data-dir=" + str(root / "edge"), url,
            ], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            active_port = root / "edge" / "DevToolsActivePort"
            deadline = time.monotonic() + 20
            while not active_port.exists() and time.monotonic() < deadline:
                time.sleep(0.1)
            if not active_port.exists():
                raise TimeoutError("Edge did not create DevToolsActivePort")

            port = active_port.read_text(encoding="utf-8").splitlines()[0]
            page = next(item for item in json.load(
                urlopen(f"http://127.0.0.1:{port}/json/list", timeout=5)
            ) if item["type"] == "page")
            with connect(page["webSocketDebuggerUrl"], open_timeout=10) as ws:
                sequence = 0

                def command(method: str, params=None):
                    nonlocal sequence
                    sequence += 1
                    command_id = sequence
                    ws.send(json.dumps({"id": command_id, "method": method,
                                        "params": params or {}}))
                    while True:
                        message = json.loads(ws.recv(timeout=15))
                        if message.get("id") == command_id:
                            if "error" in message:
                                raise RuntimeError(message["error"])
                            return message.get("result", {})

                def evaluate(expression: str):
                    result = command("Runtime.evaluate", {
                        "expression": expression,
                        "returnByValue": True,
                        "awaitPromise": True,
                    })
                    if "exceptionDetails" in result.get("result", {}):
                        raise RuntimeError(result["exceptionDetails"])
                    return result.get("result", {}).get("value")

                def wait(expression: str):
                    until = time.monotonic() + 20
                    while time.monotonic() < until:
                        if evaluate(expression):
                            return
                        time.sleep(0.15)
                    raise TimeoutError(f"UI did not reach expected state: {expression}")

                command("Page.enable")
                command("Emulation.setDeviceMetricsOverride", {
                    "width": WIDTH,
                    "height": HEIGHT,
                    "deviceScaleFactor": 1,
                    "mobile": False,
                })
                wait("document.documentElement.lang === 'en' && document.querySelector('#title')?.textContent === 'Overview'")
                wait("document.querySelector('#content')?.textContent.length > 100")

                def capture(name: str):
                    shot = command("Page.captureScreenshot", {
                        "format": "png",
                        "fromSurface": True,
                        "captureBeyondViewport": False,
                    })
                    (output / name).write_bytes(base64.b64decode(shot["data"]))

                capture("overview.png")
                evaluate("switchTab('Блоки автомобиля')")
                wait("document.querySelectorAll('#ecuTiles .ecu-tile').length === 23")
                wait("document.querySelector('#ecuBoardCount')?.textContent.includes('23 blocks · test offline catalog')")
                wait("document.querySelector('#ecuTiles').textContent.includes('Catalog · no Health Check data')")
                capture("ecu-catalog.png")
        finally:
            if browser:
                browser.terminate()
                browser.wait(timeout=5)
            app.terminate()
            app.wait(timeout=5)


if __name__ == "__main__":
    if len(sys.argv) != 4:
        raise SystemExit("usage: capture_readme_screenshots.py APP.exe EDGE.exe OUTPUT_DIR")
    run(Path(sys.argv[1]).resolve(), Path(sys.argv[2]).resolve(), Path(sys.argv[3]).resolve())
