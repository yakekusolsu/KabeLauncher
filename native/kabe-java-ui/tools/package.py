"""Generate original KabeJavaUI assets and optionally package a client .mcmod."""
import argparse
import json
from pathlib import Path
import shutil
import struct
import uuid
import zipfile
import zlib

ROOT = Path(__file__).resolve().parents[1]
HEADER_ID = "72bc0bdf-8514-4d02-9c37-37d4eb617d91"
MODULE_ID = "c9088c20-d1ee-40a7-a1b8-5c7bf01392f7"


def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def selected_slot_png():
    # Original 24px pixel frame, centered over the 20x22 hotbar slot.
    def chunk(kind, data):
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xffffffff)

    rows = bytearray()
    for y in range(24):
        rows.append(0)
        for x in range(24):
            edge = min(x, y, 23 - x, 23 - y)
            if edge == 0:
                pixel = (36, 36, 36, 255)
            elif edge == 1:
                pixel = (245, 245, 245, 255) if x < 12 or y < 12 else (174, 174, 174, 255)
            else:
                pixel = (0, 0, 0, 0)
            rows.extend(pixel)
    return (b"\x89PNG\r\n\x1a\n"
            + chunk(b"IHDR", struct.pack(">IIBBBBB", 24, 24, 8, 6, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(bytes(rows)))
            + chunk(b"IEND", b""))


def hotbar_patch():
    labels = []
    for index in range(9):
        labels.append({f"kabe_slot_{index + 1}": {
            "type": "label", "text": str(index + 1), "localize": False,
            "font_size": "small", "shadow": True, "color": [0.9, 0.9, 0.9],
            "size": [8, 8], "anchor_from": "top_left", "anchor_to": "top_left",
            "offset": [1 + index * 20, 0], "layer": 12
        }})
    return {
        "namespace": "hud",
        "hotbar_slot_selected_image": {"texture": "textures/kabe_java_ui/selected"},
        "hotbar_grid_frame": {"modifications": [{
            "array_name": "controls", "operation": "insert_back",
            "value": [{"kabe_slot_numbers": {
                "type": "panel", "size": ["100%", "100%"], "layer": 12,
                "bindings": [{"binding_name": "#hotbar_visible", "binding_name_override": "#visible"}],
                "controls": labels
            }}]
        }]}
    }


def inventory_patch():
    # Keep the engine's item grids, focus handling and slot bindings intact.
    return {
        "namespace": "crafting",
        "crafting_panel_2x2": {
            "size": [80, 83], "anchor_from": "top_right",
            "anchor_to": "top_right", "offset": [0, 0]
        }
    }


def generate_pack(pack):
    write_json(pack / "manifest.json", {
        "format_version": 2,
        "header": {"name": "Kabe Java UI", "description": "Java-inspired client UI",
                   "uuid": HEADER_ID, "version": [0, 1, 0], "min_engine_version": [1, 21, 0]},
        "modules": [{"type": "resources", "uuid": MODULE_ID, "version": [0, 1, 0]}]
    })
    write_json(pack / "ui" / "hud_screen.json", hotbar_patch())
    write_json(pack / "ui" / "inventory_screen.json", inventory_patch())
    texture = pack / "textures" / "kabe_java_ui" / "selected.png"
    texture.parent.mkdir(parents=True, exist_ok=True)
    texture.write_bytes(selected_slot_png())


def package(dll, output):
    if not dll.is_file() or dll.suffix.lower() != ".dll":
        raise ValueError("--dll must point to the built Windows client DLL")
    output.parent.mkdir(parents=True, exist_ok=True)
    # Generate in a temporary directory so no unrelated output is removed.
    import tempfile
    with tempfile.TemporaryDirectory() as temp:
        pack = Path(temp) / "resource_packs" / "KabeJavaUI"
        generate_pack(pack)
        with zipfile.ZipFile(output, "w", zipfile.ZIP_DEFLATED) as archive:
            archive.write(ROOT / "manifest.json", "manifest.json")
            archive.write(dll, "KabeJavaUI.dll")
            for path in sorted(pack.rglob("*")):
                if path.is_file():
                    archive.write(path, path.relative_to(Path(temp)).as_posix())


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--preview", type=Path, help="Write a resource pack to this directory")
    parser.add_argument("--dll", type=Path)
    parser.add_argument("--mcmod", type=Path)
    args = parser.parse_args()
    if bool(args.dll) != bool(args.mcmod) or not (args.preview or args.dll):
        parser.error("Use --preview DIR and/or --dll FILE --mcmod FILE")
    if args.preview:
        generate_pack(args.preview)
    if args.dll:
        package(args.dll, args.mcmod)


if __name__ == "__main__":
    main()
