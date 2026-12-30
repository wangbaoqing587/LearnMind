"""Install LearnMind notices alongside the platform executables."""
from pathlib import Path
import re
import shutil
import sys

NOTICES = Path("licenses/ThirdPartyNotices.txt")
COMPONENTS = Path("licenses/Components.txt")
# Older packages used <project>-<upstream filename> before consolidation.
LEGACY = {"Wails-MIT.txt"}
for project, filename in re.findall(
    r"^([\w.-]+) (LICENSE|THIRD_PARTY_NOTICES\.md)$",
    NOTICES.read_text(encoding="utf-8"), re.MULTILINE,
):
    LEGACY.add(f"{project}-{filename}")


def check_notices():
    text = NOTICES.read_text(encoding="utf-8")
    for marker in ("Copyright (C) 2026 Tencent", "Lea Anthony", "Third-party notices and corresponding source"):
        if marker not in text:
            raise ValueError(f"{NOTICES} is missing {marker}")


def install(target):
    check_notices()
    if not COMPONENTS.read_bytes().strip():
        raise ValueError(f"{COMPONENTS} is empty")
    directory = target / "licenses"
    directory.mkdir(parents=True, exist_ok=True)
    for source in (NOTICES, COMPONENTS):
        shutil.copy2(source, directory)
    for name in LEGACY:
        (directory / name).unlink(missing_ok=True)


if __name__ == "__main__":
    install(Path(sys.argv[1]))
