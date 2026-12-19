"""Build and check a standalone starter source archive with Python 3.9+."""

import argparse
import hashlib
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--render", action="store_true", help="test the garden and inspector with OpenGL 4.1")
    args = parser.parse_args()
    root = Path(__file__).resolve().parents[1]
    starter = root / "starter"

    with tempfile.TemporaryDirectory() as tmp:
        work = Path(tmp)
        archive = work / "lantern-garden.zip"
        with zipfile.ZipFile(archive, "w", zipfile.ZIP_DEFLATED) as out:
            for name in ("go.mod", "go.sum", "LICENSE"):
                out.write(root / name, name)
            for pattern in ("engine/*.go", "engine/shaders/*.glsl", "engine/assets/*", "engine/lightinspect/*.go"):
                for path in sorted(root.glob(pattern)):
                    if not path.name.endswith("_test.go"):
                        out.write(path, path.relative_to(root))
            for pattern in ("main.go", "main_test.go", "*.md", "*-LICENSE.txt", "res/*"):
                for path in sorted(starter.glob(pattern)):
                    out.write(path, path.relative_to(starter))

        project = work / "unpacked"
        shutil.unpack_archive(archive, project)
        if (project / "LICENSE").read_bytes() != (root / "LICENSE").read_bytes():
            raise RuntimeError("Incorrect LICENSE in starter archive")
        notice = "ProggyClean-LICENSE.txt"
        if (project / notice).read_bytes() != (starter / notice).read_bytes():
            raise RuntimeError("Incorrect font licence in starter archive")
        env = dict(os.environ, GOWORK="off")
        subprocess.run(["go", "build", "-mod=readonly", "./..."], cwd=project, env=env, check=True)
        if args.render:
            env["GO_ENGINE_DEMO"] = "1"
            subprocess.run(["go", "test", "-count=1", "-v", "."], cwd=project, env=env, check=True)

        dist = root / "dist"
        dist.mkdir(exist_ok=True)
        shutil.copyfile(archive, dist / archive.name)
        digest = hashlib.sha256(archive.read_bytes()).hexdigest()
        (dist / (archive.name + ".sha256")).write_bytes(f"{digest}  {archive.name}\n".encode())
        print(dist / archive.name)


if __name__ == "__main__":
    main()
