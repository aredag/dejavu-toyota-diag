"""Offline API smoke for the public build. No vehicle, local archives, or adapter is used."""
import json
import subprocess
import sys
import tempfile
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen


def run(exe: Path) -> None:
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as temporary:
        profile = Path(temporary) / "data" / "catalog" / "vehicle-profile.json"
        profile.parent.mkdir(parents=True)
        profile.write_text(json.dumps({"manufacturer": "FAW Toyota", "model": "Corolla Cross Hybrid",
                                       "modelYear": 2026, "modelFamily": "MXGH10L-BHXJBC",
                                       "engine": "M20G-FXS", "market": "China", "vin": ""}),
                           encoding="utf-8")
        app = subprocess.Popen([str(exe), "-no-browser", "-data-root", temporary],
                               stdout=subprocess.PIPE, text=True)
        try:
            base = app.stdout.readline().strip()
            origin = "http://" + base.split("//", 1)[1].split("/", 1)[0]

            def api(path: str, payload=None):
                body = json.dumps(payload).encode() if payload is not None else None
                request = Request(base + "api/" + path, data=body,
                                  headers={"Origin": origin,
                                           "Content-Type": "application/json"})
                with urlopen(request, timeout=10) as response:
                    return json.load(response)

            assert api("ui-layout")["language"] == "en"
            identity = api("obd-identity")
            assert identity["available"] is False and identity["status"] == "not_run"
            assert api("driver-transport")["selected"].get("connectionType", "") == ""
            transport = api("driver-transport", {"type": "bluetooth"})["selected"]
            assert transport["connectionType"] == "bluetooth"
            assert api("link")["adapterConnectionType"] == "bluetooth"
            try:
                api("driver-transport", {"type": "automatic-guess"})
            except HTTPError as error:
                assert error.code == 400
            else:
                raise AssertionError("Unsupported adapter connection metadata was accepted")
            try:
                api("action", {"Action": "obd_identify", "Consent": False})
            except HTTPError as error:
                assert error.code == 400 and "consent" in error.read().decode("utf-8")
            else:
                raise AssertionError("Mode 09 action was accepted without explicit consent")
            languages = json.loads(urlopen(base + "locales/index.json", timeout=10).read())
            assert languages.get("en") == "English" and languages.get("ru") == "Русский", languages
            assert json.loads(urlopen(base + "locales/en.json", timeout=10).read())
            saved = api("ui-layout", {"language": "ru"})
            assert saved["language"] == "ru" and api("ui-layout")["language"] == "ru"
            api("ui-layout", {"collapsed": True})
            layout = api("ui-layout")
            assert layout["collapsed"] is True and layout["language"] == "ru"
            try:
                api("ui-layout", {"language": "xx"})
            except HTTPError as error:
                assert error.code == 400
            else:
                raise AssertionError("Unsupported locale was accepted")

            trace = api("trace-isotp", {"frames": [
                {"canId": "7E8", "direction": "RX", "data": "10 0A 62 F1 81 01 02 03"},
                {"canId": "7E8", "direction": "RX", "data": "21 04 05 06 07 08 09"},
            ]})
            message = trace["streams"][0]["messages"][0]
            assert message["status"] == "complete"
            assert message["payload"] == "62F18101020304050607"
            assert trace["txPerformed"] is False
            coverage = api("coverage")
            assert len(coverage["ecus"]) == 23, len(coverage["ecus"])
            assert all(item.get("catalogOnly") is True and item.get("connected") is None
                       for item in coverage["ecus"])
            assert coverage["vehicleProfile"]["modelFamily"] == "MXGH10L-BHXJBC"
            assert coverage["routeProfileMatches"] is True
            assert api("vehicle-profile")["routeProfileMatches"] is True
            other_profile = {"manufacturer": "Toyota", "model": "RAV4 Hybrid",
                             "modelYear": 2023, "modelFamily": "XA50",
                             "engine": "A25A-FXS", "market": "North America"}
            saved_profile = api("vehicle-profile", other_profile)
            assert saved_profile["routeProfileMatches"] is False
            stored_profile = json.loads(profile.read_text(encoding="utf-8"))
            assert stored_profile["model"] == "RAV4 Hybrid" and stored_profile["vin"] == ""
            try:
                api("vehicle-profile", {**other_profile, "vin": "SHOULD-NOT-BE-ACCEPTED"})
            except HTTPError as error:
                assert error.code == 400
            else:
                raise AssertionError("vehicle-profile API accepted protected VIN input")
            target_profile = {"manufacturer": "FAW Toyota", "model": "Corolla Cross Hybrid",
                              "modelYear": 2026, "modelFamily": "MXGH10L-BHXJBC",
                              "engine": "M20G-FXS", "market": "China"}
            assert api("vehicle-profile", target_profile)["routeProfileMatches"] is True
            integrations = api("integrations")["integrations"]
            cli = next(item for item in integrations if item["id"] == "toyota-cli")
            assert cli["status"].startswith("Not bundled")
            profile_data = json.loads(profile.read_text(encoding="utf-8"))
            profile_data["model"] = "RAV4"
            profile.write_text(json.dumps(profile_data), encoding="utf-8")
            assert api("ecu-routes")["routeProfileMatches"] is False
            try:
                api("action", {"Action": "ecu_identity", "ECUId": 372})
            except HTTPError as error:
                assert error.code == 400
                assert "scoped to the FAW" in error.read().decode("utf-8")
            else:
                raise AssertionError("a FAW route request was allowed for a different model profile")
            catalog = api("toyo-catalog")
            assert catalog["available"] is False
            print("API smoke: adapter connection metadata, Mode 09 consent gate, locale persistence, ISO-TP, profile editor, route guard, 23 cards and integrations OK")
        finally:
            app.terminate()
            app.wait(timeout=5)


if __name__ == "__main__":
    run(Path(sys.argv[1]).resolve())
