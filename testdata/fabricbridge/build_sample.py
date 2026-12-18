"""Build a small original Fabric metadata JAR for static bridge tests."""
from pathlib import Path
import subprocess
import sys
import tempfile
import zipfile

root = Path(__file__).parent / "samplehud"
output = Path(sys.argv[1]) if len(sys.argv) > 1 else Path("samplehud.jar")
output.parent.mkdir(parents=True, exist_ok=True)
with tempfile.TemporaryDirectory() as temp:
    subprocess.run(["javac", "-d", temp, str(root / "src/example/SampleHud.java")], check=True)
    with zipfile.ZipFile(output, "w", zipfile.ZIP_DEFLATED) as jar:
        for name in ("fabric.mod.json", "kabe.bridge.json", "LICENSE"):
            jar.write(root / name, name)
        jar.write(Path(temp) / "example/SampleHud.class", "example/SampleHud.class")
print(output)
