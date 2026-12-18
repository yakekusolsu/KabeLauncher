import itertools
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
                self.assertEqual(json.loads(archive.read("config/kabe-java-ui.json")), module.DEFAULT_SETTINGS)
                base = "resource_packs/KabeJavaUI/"
                manifest = json.loads(archive.read(base + "manifest.json"))
                self.assertNotEqual(manifest["header"]["uuid"], manifest["modules"][0]["uuid"])
                self.assertEqual(archive.read(base + "textures/kabe_java_ui/selected.png")[:8], b"\x89PNG\r\n\x1a\n")
                for name in archive.namelist():
                    if name.endswith(".json"):
                        json.loads(archive.read(name))

    def test_all_setting_combinations(self):
        for numbers, style, layout in itertools.product(
                (False, True), ("classic", "vanilla"), ("java", "bedrock")):
            settings = {
                "show_hotbar_numbers": numbers,
                "selection_style": style,
                "inventory_layout": layout,
            }
            with self.subTest(settings=settings), tempfile.TemporaryDirectory() as tmp:
                pack = Path(tmp) / "pack"
                module.generate_pack(pack, settings)
                hud_path = pack / "ui" / "hud_screen.json"
                self.assertEqual(hud_path.exists(), numbers or style == "classic")
                if hud_path.exists():
                    hud = json.loads(hud_path.read_text(encoding="utf-8"))
                    self.assertEqual("hotbar_grid_frame" in hud, numbers)
                    self.assertEqual("hotbar_slot_selected_image" in hud, style == "classic")
                self.assertEqual((pack / "textures/kabe_java_ui/selected.png").exists(), style == "classic")
                self.assertEqual((pack / "ui/inventory_screen.json").exists(), layout == "java")
                self.assertTrue((pack / "manifest.json").is_file())

    def test_invalid_settings(self):
        for value in ([], {"show_hotbar_numbers": 1}, {"selection_style": "other"},
                      {"inventory_layout": "other"}, {"unknown": True}):
            with self.subTest(value=value), self.assertRaises(ValueError):
                module.validate_settings(value)

    def test_nonempty_preview_is_preserved(self):
        with tempfile.TemporaryDirectory() as tmp:
            pack = Path(tmp)
            marker = pack / "keep.txt"
            marker.write_text("keep", encoding="utf-8")
            with self.assertRaises(ValueError):
                module.generate_pack(pack)
            self.assertEqual(marker.read_text(encoding="utf-8"), "keep")

    def test_missing_dll_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(ValueError):
                module.package(Path(tmp) / "missing.dll", Path(tmp) / "out.mcmod")


if __name__ == "__main__":
    unittest.main()
