"""Build and verify both portable Windows ZIPs plus the standalone demo."""
from hashlib import sha256
from pathlib import Path
from struct import unpack_from
from subprocess import run
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile
import os
import sys

root = Path(__file__).resolve().parents[1]
out = Path(sys.argv[1]).resolve() if len(sys.argv) > 1 else root / "dist"
out.mkdir(parents=True, exist_ok=True)


def go(*args, env=None):
    run(["go", *args], cwd=root, env=env, check=True)


go("generate", ".")
go("test", "./...")
assets = []
for arch, name, machine in [("amd64", "x64", 0x8664), ("arm64", "ARM64", 0xAA64)]:
    env = dict(os.environ, GOOS="windows", GOARCH=arch, CGO_ENABLED="0")
    go("vet", "./...", env=env)
    target = out / f"EdgeDeck-Windows-{name}.zip"
    with TemporaryDirectory() as tmp:
        exe = Path(tmp) / "EdgeDeck.exe"
        go("build", "-trimpath", "-ldflags=-s -w -H=windowsgui", "-o", str(exe), ".", env=env)
        data = exe.read_bytes()
        pe = unpack_from("<I", data, 60)[0]
        if (data[pe:pe+4] != b"PE\0\0" or unpack_from("<H", data, pe+4)[0] != machine
                or unpack_from("<H", data, pe+24+68)[0] != 2 or b".rsrc" not in data):
            raise RuntimeError(f"Invalid Windows GUI target for {arch}")
        with ZipFile(target, "w", compression=ZIP_DEFLATED) as archive:
            archive.write(exe, exe.name)
            for path in ["NOTICE.txt", "README.md", "docs/testing.md", "docs/studio.png"]:
                archive.write(root / path, path)
        with ZipFile(target) as archive:
            if archive.testzip() or archive.read(exe.name) != data:
                raise RuntimeError("Invalid ZIP contents")
    assets.append(target)
    print("Verified", target.name)

demo = out / "EdgeDeck-Demo.html"
run([sys.executable, str(root / "tools/preview.py"), str(demo)], check=True)
assets.append(demo)
checksums = "".join(f"{sha256(p.read_bytes()).hexdigest()}  {p.name}\n" for p in assets)
(out / "SHA256SUMS.txt").write_text(checksums, encoding="ascii")
print(checksums)
