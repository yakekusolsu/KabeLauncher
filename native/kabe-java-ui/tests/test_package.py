import importlib.util
import json
from pathlib import Path
import tempfile
import unittest
import zipfile

SCRIPT = Path(__file__).resolve().parents[1] / "tools" / "package.py"
spec = importlib.util.spec_from_file_location("kabe_package", SCRIPT)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class PackageTests(unittest.TestCase):
    def test_hotbar_and_inventory(self):
        hud = module.hotbar_patch()
        labels = hud["hotbar_grid_frame"]["modifications"][0]["value"][0]["kabe_slot_numbers"]["controls"]
        self.assertEqual([next(iter(x.values()))["text"] for x in labels], list("123456789"))
        self.assertEqual(hud["hotbar_slot_selected_image"]["texture"], "textures/kabe_java_ui/selected")
        self.assertEqual(module.inventory_patch()["crafting_panel_2x2"]["anchor_to"], "top_right")

    def test_package_layout(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            dll = root / "test.dll"
            dll.write_bytes(b"test fixture")
            output = root / "test.mcmod"
            module.package(dll, output)
            with zipfile.ZipFile(output) as archive:
                self.assertIn("manifest.json", archive.namelist())
                self.assertIn("KabeJavaUI.dll", archive.namelist())
                base = "resource_packs/KabeJavaUI/"
                manifest = json.loads(archive.read(base + "manifest.json"))
                self.assertNotEqual(manifest["header"]["uuid"], manifest["modules"][0]["uuid"])
                self.assertEqual(archive.read(base + "textures/kabe_java_ui/selected.png")[:8], b"\x89PNG\r\n\x1a\n")
                for name in archive.namelist():
                    if name.endswith(".json"):
                        json.loads(archive.read(name))

    def test_missing_dll_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(ValueError):
                module.package(Path(tmp) / "missing.dll", Path(tmp) / "out.mcmod")


if __name__ == "__main__":
    unittest.main()
