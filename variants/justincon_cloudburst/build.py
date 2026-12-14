"""Build Cloudburst in isolation, leaving the snow generator and its outputs intact."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import zipfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
BUILD = ROOT / "build"
BIN = BUILD / "bin"
MAP = "justincon_wx"
SNOW = "justincon_2026"


def run(*cmd, cwd=ROOT, log=None, timeout=600):
    print("Running", " ".join(map(str, cmd)), flush=True)
    if log is None:
        subprocess.run(cmd, cwd=cwd, check=True, timeout=timeout)
        return
    with log.open("wb") as f:
        result = subprocess.run(cmd, cwd=cwd, stdout=f, stderr=subprocess.STDOUT, timeout=timeout)
    if log.suffix == ".json" and result.returncode == 0:
        return
    lines = log.read_text(errors="replace").splitlines()
    print("\n".join(lines[-30:] if result.returncode else lines[-1:]), flush=True)
    result.check_returncode()


def generate(work, generator):
    # The Go generator locates its output and fonts relative to go.mod.
    shutil.copyfile(ROOT / "go.mod", work / "go.mod")
    fonts = Path("tools/mapkit/fonts")
    shutil.copytree(ROOT / fonts, work / fonts)
    if generator is None:
        generator = work / SNOW
        run("go", "build", "-o", generator, "./maps/" + SNOW)
    run(generator, cwd=work)
    run(sys.executable, "-B", HERE / "summer/remix.py", cwd=work)
    out = work / "build" / MAP
    run(sys.executable, "-B", HERE / "weather/weather.py", "build/justincon_rain", out, cwd=work)
    run(sys.executable, "-B", HERE / "weather/raincheck.py", out / "valve/models" / MAP, cwd=work)
    run(generator, "routes", cwd=work, log=out / "routes.json")
    run(generator, "views", cwd=work, log=out / "views.json")
    views = out / "views.json"
    combined = json.loads(views.read_text()) + json.loads((HERE / "views.json").read_text())
    views.write_text(json.dumps(combined) + "\n")
    return out


def compile_and_check(work, out, draft):
    rev = (ROOT / "tools/sdhlt.rev").read_text().strip()
    tools = BUILD / "sdhlt" / rev / "tools"
    for stage, flags in [
        ("CSG", ["-nowadtextures"]),
        ("BSP", ["-maxnodesize", "2048"]),
        ("VIS", ["-fast"] if draft else []),
        ("RAD", ["-fast", "-bounce", "2"] if draft else []),
    ]:
        run(tools / ("sdHL" + stage), *flags, MAP, cwd=out, log=out / (stage + ".log"), timeout=1800)
    # mapcheck play reads the spawn allowance under maps/<name> in its working directory.
    metadata = work / "maps" / MAP
    metadata.mkdir(parents=True)
    shutil.copyfile(HERE / "map.toml", metadata / "map.toml")
    bsp = out / (MAP + ".bsp")
    for check, args in [
        ("structure", []), ("placements", []), ("wiring", []), ("assets", [out / "valve"]),
        ("routes", [out / "routes.json"]), ("views", [out / "views.json"]), ("play", [out / "plan.png"]),
    ]:
        run(BIN / "mapcheck", check, bsp, *args, cwd=work, log=out / (check + ".txt"))
    shutil.copyfile(bsp, out / "valve/maps" / bsp.name)


def package(out):
    valve = out / "valve"
    manifest = valve / "maps" / (MAP + ".res")
    refs = {s for s in manifest.read_text().splitlines() if s and not s.startswith("//")}
    paths = sorted(p.relative_to(valve).as_posix() for p in valve.rglob("*") if p.is_file())
    if set(paths) != refs | {f"maps/{MAP}.res", f"maps/{MAP}.bsp"} or any(MAP not in p for p in paths):
        raise ValueError("Unexpected or missing Cloudburst game files")
    archive = out / "JustinCon-Cloudburst.zip"
    with zipfile.ZipFile(archive, "w") as z:
        # Fixed timestamps keep the package independent of the checkout date.
        for name in ["README.md"] + ["valve/" + p for p in paths]:
            path = HERE / name if name == "README.md" else out / name
            z.writestr(zipfile.ZipInfo(name), path.read_bytes(), zipfile.ZIP_DEFLATED, compresslevel=9)
    with zipfile.ZipFile(archive) as z:
        if z.testzip() is not None:
            raise ValueError("ZIP integrity check failed")
    print("Packaged", len(paths), "game files")
    print("BSP SHA-256", hashlib.sha256((out / (MAP + ".bsp")).read_bytes()).hexdigest())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--draft", action="store_true", help="Fast VIS and draft lighting")
    parser.add_argument("--generator", type=Path, help="Existing JustinCon 2026 generator from this checkout")
    args = parser.parse_args()
    run("make", "tools", "sdhlt", timeout=1800)
    with tempfile.TemporaryDirectory(dir=BUILD, prefix="cloudburst-") as tmp:
        work = Path(tmp)
        out = generate(work, args.generator.resolve() if args.generator else None)
        compile_and_check(work, out, args.draft)
        package(out)
        dest = BUILD / (MAP + "_draft" if args.draft else MAP)
        dest.mkdir(exist_ok=True)
        for path in out.iterdir():
            if path.name == "valve" or path.suffix in {".bsp", ".map", ".wad", ".zip", ".txt", ".json", ".png", ".log"}:
                if path.is_dir():
                    shutil.copytree(path, dest / path.name, dirs_exist_ok=True)
                else:
                    path.replace(dest / path.name)
        print("Ready:", dest / "JustinCon-Cloudburst.zip")


if __name__ == "__main__":
    main()
