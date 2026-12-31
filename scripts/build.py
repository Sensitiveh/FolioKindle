"""Test the pinned engine and create a portable distribution. Run from repo root."""
import hashlib
import os
from pathlib import Path
import platform
import plistlib
import shutil
import subprocess
import sys
import tarfile
import zipfile

VERSION = "1.0.0"
ENGINE = "v0.5.5"
DIGESTS = {
    "macos-arm64.tar.gz": "44634d191cf726955ed6d99297d47545e04a0f513655e2b762b0eeac8a4a0ea0",
    "windows-x64.zip": "2c32ffef8236ec810961b144a56a4efd0e70915f9f83e8ee4a6de7ae9c00ff27",
}
win = sys.platform == "win32" or "--windows" in sys.argv
if not win and (sys.platform != "darwin" or platform.machine() != "arm64"):
    sys.exit("Build on Apple Silicon or Windows x64")
target = "windows-x64" if win else "macos-arm64"
suffix = ".exe" if win else ""
dist = Path("dist")
stage = Path("build") / target
if stage.exists():
    shutil.rmtree(stage)
dist.mkdir(exist_ok=True)
app = stage / ("FolioKindle" if win else "FolioKindle.app")
bindir = app if win else app / "Contents/MacOS"
res = app / "licenses" if win else app / "Contents/Resources"
bindir.mkdir(parents=True)
res.mkdir(parents=True)
archive = target + (".zip" if win else ".tar.gz")
name = f"epub3-kindle-{ENGINE}-{archive}"
path = Path("build") / name
if not path.exists():
    url = f"https://github.com/cbz-tools/Epub3-Kindle/releases/download/{ENGINE}/{name}"
    subprocess.run(["curl", "-fsSL", "--retry", "3", "-o", path, url], check=True)
if hashlib.sha256(path.read_bytes()).hexdigest() != DIGESTS[archive]:
    path.unlink()
    sys.exit("Engine archive checksum mismatch")
engine = bindir / ("epub3-kindle" + suffix)
with (zipfile.ZipFile(path) if win else tarfile.open(path)) as bundle:
    for file in [engine, res / "LICENSE", res / "THIRDPARTY_LICENSES.md"]:
        src = bundle.open(file.name) if win else bundle.extractfile(file.name)
        file.write_bytes(src.read())
engine.chmod(0o755)

env = dict(os.environ, FOLIO_ENGINE=str(engine.resolve()), FOLIO_PYTHON=sys.executable)
if win:
    env.update(GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    subprocess.run(["go", "run", "github.com/akavel/rsrc@v0.10.2", "-ico", "resources/Folio.ico",
                    "-manifest", "resources/app.manifest", "-o", "rsrc_windows_amd64.syso"], check=True)
else:
    env.update(MACOSX_DEPLOYMENT_TARGET="13.0", CGO_CFLAGS="-O2 -mmacosx-version-min=13.0",
               CGO_LDFLAGS="-mmacosx-version-min=13.0")
    shutil.copyfile("resources/Folio.icns", res / "Folio.icns")
    info = dict(CFBundleDisplayName="折页", CFBundleName="FolioKindle", CFBundleExecutable="FolioKindle",
                CFBundleIdentifier="io.github.Sensitiveh.FolioKindle", CFBundlePackageType="APPL",
                CFBundleVersion=VERSION, CFBundleShortVersionString=VERSION, CFBundleIconFile="Folio.icns",
                LSMinimumSystemVersion="13.0", NSHighResolutionCapable=True, CFBundleDevelopmentRegion="zh_CN")
    (app / "Contents/Info.plist").write_bytes(plistlib.dumps(info))
if not win or sys.platform == "win32":
    subprocess.run(["go", "test", "-count=1", "-v", "./..."], env=env, check=True)
flags = "-s -w" + (" -H windowsgui" if win else "")
subprocess.run(["go", "build", "-tags", "desktop,production", "-trimpath", "-ldflags", flags,
                "-o", bindir / ("FolioKindle" + suffix), "."], env=env, check=True)
modules = subprocess.check_output(["go", "list", "-deps", "-tags", "desktop,production",
    "-f", "{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}", "."], env=env, text=True)
goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True).strip()
with (res / "Go-Licenses.txt").open("w", encoding="utf-8") as notices:
    go_license = Path(goroot) / "LICENSE"
    if not go_license.exists():  # Homebrew keeps the license above libexec.
        go_license = Path(goroot).parent / "LICENSE"
    print(go_license.read_text(encoding="utf-8"), file=notices)
    for item in sorted(set(modules.splitlines())):
        if not item:
            continue
        module, folder = item.split("|", 1)
        for license_file in Path(folder).glob("LICENSE*"):
            if license_file.is_file():
                print(module, license_file.read_text(encoding="utf-8"), sep="\n", file=notices)
base = dist / f"FolioKindle-{VERSION}-{target}"
if win:
    shutil.make_archive(str(base), "zip", stage, app.name)
else:
    for item in [engine, app]:
        subprocess.run(["codesign", "--force", "--sign", "-", item], check=True)
    subprocess.run(["codesign", "--verify", "--deep", "--strict", app], check=True)
    subprocess.run(["ditto", "-c", "-k", "--keepParent", app, str(base) + ".zip"], check=True)
print(str(base) + ".zip")
