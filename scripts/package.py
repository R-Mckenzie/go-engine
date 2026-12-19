"""Build, archive and smoke-test a native demo release using Python 3.9+."""

import argparse
import hashlib
from pathlib import Path
import shutil
import subprocess
import tempfile


def smoke(executable, flag, expected, cwd):
    result = subprocess.run(
        [str(executable), flag], cwd=cwd, timeout=120, text=True,
        stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
    )
    print(result.stdout, end="")
    result.check_returncode()
    if expected not in result.stdout:
        raise RuntimeError(f"{flag} exited without reporting completion")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--render", action="store_true",
                        help="also render the hall and crypt (requires OpenGL 4.1)")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    system, arch = subprocess.check_output(
        ["go", "env", "GOOS", "GOARCH"], cwd=root, text=True
    ).split()
    name = f"go-engine-{system}-{arch}"
    binary = "go-engine.exe" if system == "windows" else "go-engine"
    archive_format = "zip" if system == "windows" else "gztar"

    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp).resolve()
        stage = work / "stage"
        stage.mkdir()
        subprocess.run(
            ["go", "build", "-mod=readonly", "-trimpath", "-ldflags=-s -w", "-o", str(stage / binary), "."],
            cwd=root, check=True,
        )
        for document in ("LICENSE", "README.md", "ARCHITECTURE.md"):
            shutil.copyfile(root / document, stage / document)
        notice = "ProggyClean-LICENSE.txt"
        shutil.copyfile(root / "starter" / notice, stage / notice)
        (stage / "docs").mkdir()
        for guide in (root / "docs").glob("*.md"):
            shutil.copyfile(guide, stage / "docs" / guide.name)
        archive = Path(shutil.make_archive(str(work / name), archive_format, stage))
        unpacked = work / "unpacked"
        shutil.unpack_archive(archive, unpacked)
        if (unpacked / "LICENSE").read_bytes() != (root / "LICENSE").read_bytes():
            raise RuntimeError("Incorrect LICENSE in demo archive")
        if (unpacked / notice).read_bytes() != (root / "starter" / notice).read_bytes():
            raise RuntimeError("Incorrect font licence in demo archive")
        empty = work / "empty"
        empty.mkdir()
        smoke(unpacked / binary, "-check-assets", "Embedded assets OK", empty)
        if args.render:
            for room in ("hall", "crypt"):
                smoke(unpacked / binary, f"-profile-{room}", "120 frames |", empty)

        dist = root / "dist"
        dist.mkdir(exist_ok=True)
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        shutil.copyfile(archive, dist / archive.name)
        (dist / (archive.name + ".sha256")).write_bytes(
            f"{digest}  {archive.name}\n".encode()
        )
        print(dist / archive.name)


if __name__ == "__main__":
    main()
