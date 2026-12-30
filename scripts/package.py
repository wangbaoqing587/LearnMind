"""Assemble local LearnMind distributions. Run after make mac and make cross."""
from pathlib import Path
import hashlib
import shutil
import zipfile
import os
from io import StringIO
from package_licenses import COMPONENTS, NOTICES, LEGACY, check_notices, install

dist = Path("dist")
excluded = {"README.md", "AGENTS.md", "docs"}
platform_excluded = excluded | {"go.mod"}

def copy_build(source, target):
    def ignore_root(path, names):
        return platform_excluded.intersection(names) if Path(path) == Path(source) else set()
    shutil.copytree(source, target, dirs_exist_ok=True, ignore=ignore_root)

check_notices()
for dependency in (Path(".build/vendor/modules.txt"), Path("frontend/node_modules/vue/LICENSE")):
    if not dependency.is_file():
        raise FileNotFoundError(dependency)
for source, target in (("windows","windows-amd64"), ("linux","linux-arm64")):
    copy_build(Path(".build/cross")/source,dist/target)
with StringIO() as out:
    for base in [Path(".build/vendor"),Path("frontend/node_modules")]:
        for p in sorted(base.rglob("*")):
            if not p.is_file() or not p.name.lower().startswith(("license","copyright","notice","copying")):
                continue
            if p.suffix not in ["",".txt",".md"] or p.stat().st_size>160000:
                continue
            if base.name=="node_modules" and not str(p.relative_to(base)).startswith(("vue/","@vue/","pinia/","pdfjs-dist/","@lucide/vue/","tdesign-icons-vue-next/","tdesign-vue-next/","@babel/","@jridgewell/","estree-walker/","csstype/","nanoid/")):
                continue
            if p.relative_to(base).as_posix() == "github.com/wailsapp/wails/v2/LICENSE":
                if p.read_text() not in NOTICES.read_text():
                    raise ValueError("Update the Wails license in ThirdPartyNotices.txt")
                continue
            out.write("\n===== "+str(p.relative_to(base))+" =====\n")
            out.write(p.read_text(errors="replace"))
    out.write("\nDependency versions are recorded in go.mod and frontend/package-lock.json.\n")
    COMPONENTS.write_text(out.getvalue(), encoding="utf-8")
archives=[]
def write_archive(name, pairs):
    skip = excluded if name == "source" else platform_excluded
    archive=dist/("LearnMind-1.0.0-"+name+".zip")
    with zipfile.ZipFile(archive,"w",compression=zipfile.ZIP_DEFLATED,compresslevel=6) as z:
        for p,rel in pairs:
            # Existing platform directories may contain documents from older builds.
            if rel.parts[0] in skip or (rel.parent == Path("licenses") and rel.name in LEGACY):
                continue
            assert not p.is_symlink()
            assert not p.name.endswith((".db",".key",".log",".env"))
            z.write(p,archive.stem+"/"+str(rel))
    with zipfile.ZipFile(archive) as z:
        assert z.testzip() is None
        for notice in (NOTICES, COMPONENTS):
            if z.read(archive.stem + "/" + notice.as_posix()) != notice.read_bytes():
                raise ValueError(f"Incorrect {notice} in {archive}")
    archives.append(archive)
platforms=["macos-arm64","linux-arm64","windows-amd64"]
if Path("dist/macos-amd64/LearnMind.app/Contents/MacOS/LearnMind").is_file():
    platforms.append("macos-amd64")
if Path(".build/linux-amd64/LearnMind").is_file():
    copy_build(".build/linux-amd64",dist/"linux-amd64")
    platforms.append("linux-amd64")
for name in platforms:
    target=dist/name
    (target/"go.mod").unlink(missing_ok=True)
    install(target)
    for mode in ("web","desktop"):
        if name.startswith("windows"):
            exe="learnmind-server.exe" if mode=="web" else "LearnMind.exe"
            (target/("try-"+mode+".cmd")).write_bytes(("@echo off\ncd /d \"%~dp0\"\nset \"LEARNMIND_LOCAL_MAIL=1\"\n"
                "set \"LEARNMIND_DATA=%LOCALAPPDATA%\\LearnMind-preview-"+mode+"\"\n"
                "echo Local test mode only. Verification codes are displayed on this device.\n"
                +exe+"\n").replace("\n","\r\n").encode())
        else:
            mac=name.startswith("macos")
            exe="./learnmind-server" if mode=="web" else ("./LearnMind.app/Contents/MacOS/LearnMind" if mac else "./LearnMind")
            runner=target/("try-"+mode+(".command" if mac else ".sh"))
            runner.write_text('#!/bin/sh\nset -eu\ncd "$(dirname "$0")"\n'
                'export LEARNMIND_LOCAL_MAIL=1\nexport LEARNMIND_DATA="$HOME/.learnmind-preview-'+mode+'"\n'
                'echo "本机试用模式，验证码将显示在界面中。请勿将此服务开放给他人。"\nexec '+exe+'\n')
            runner.chmod(0o755)
    write_archive(name,((p,p.relative_to(target)) for p in sorted(target.rglob("*")) if p.is_file()))
srcfiles=[Path(x) for x in [".dockerignore",".gitignore","Makefile","go.mod","go.sum"]]
for root in ("cmd","frontend","internal","licenses","scripts","web"):
    for path,dirs,files in os.walk(root):
        dirs[:]=[d for d in dirs if d not in ["node_modules","__pycache__","bin",".DS_Store"]]
        srcfiles.extend(Path(path)/file for file in files if file!=".DS_Store")
write_archive("source",[(p,p) for p in sorted(srcfiles)])
with (dist/"SHA256SUMS").open("w") as out:
    for archive in archives:
        out.write(hashlib.sha256(archive.read_bytes()).hexdigest()+"  "+archive.name+"\n")
        print(archive,round(archive.stat().st_size/1048576,1),"MB")

