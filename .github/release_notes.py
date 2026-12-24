"""Generate GitHub release notes from the English changelog."""
import json
import re
import subprocess
import sys
from pathlib import Path

VERSION = r"[0-9]+\.[0-9]+\.[0-9]+"
ZIP = "Windows x64 · itsMyMusic.exe + itsMyMusic-Console.exe."
LEGACY_SETUP = "Windows x64 · Telepítő (Setup.exe) és hordozható EXE (itsMyMusic-portable.exe)."
LEGACY_RUNTIME = " A grafikus felülethez Microsoft Edge WebView2 Runtime szükséges."


SETUP = "Windows x64 · Installer (Setup.exe) and portable executable (itsMyMusic-portable.exe)."
RUNTIME = " The desktop app requires Microsoft Edge WebView2 Runtime."
FOOTERS = {
    ZIP + LEGACY_RUNTIME: ZIP + RUNTIME,
    LEGACY_SETUP + LEGACY_RUNTIME: SETUP + RUNTIME,
    ZIP + RUNTIME: ZIP + RUNTIME,
    SETUP + RUNTIME: SETUP + RUNTIME,
}


def read_sections():
    parts = re.split(r"^## (.+)$", Path("changelog.md").read_text(encoding="utf-8"), flags=re.M)
    sections = {}
    for heading, body in zip(parts[1::2], parts[2::2]):
        if not re.fullmatch(VERSION, heading):
            raise ValueError(f"A címsor csak verziószám lehet: {heading}")
        if heading in sections or not body.strip():
            raise ValueError(f"Ismétlődő vagy üres szakasz: {heading}")
        sections[heading] = body.strip()
    return sections


def notes(sections, version, footer):
    body = sections.get(version)
    if not body:
        raise ValueError(f"Hiányzó változásnapló: {version}")
    return f"{body}\n\n---\n\n{footer}"


def backfill(sections):
    pages = subprocess.check_output([
        "gh", "api", "--paginate", "--slurp", "repos/{owner}/{repo}/releases?per_page=100"
    ])
    for page in json.loads(pages):
        for release in page:
            tag = release["tag_name"]
            match = re.fullmatch(rf"v({VERSION})-[a-f0-9]{{12}}", tag)
            current = (release["body"] or "").replace("\r\n", "\n").strip()
            if not match or release["draft"] or release["prerelease"]:
                continue
            version = match[1]
            previous, _, footer = current.rpartition("\n\n---\n\n")
            if version not in sections or footer not in FOOTERS:
                continue
            # Leave custom descriptions alone. Older generated notes contain
            # only some of the bullets from the combined version section.
            if previous and not set(previous.splitlines()) <= set(sections[version].splitlines()):
                continue
            body = notes(sections, version, FOOTERS[footer])
            if current == body:
                continue
            subprocess.run(["gh", "release", "edit", tag, "--notes-file", "-"],
                           input=body, encoding="utf-8", check=True)


if __name__ == "__main__":
    sections = read_sections()
    if sys.argv[1:] == ["--backfill"]:
        backfill(sections)
    else:
        version = Path("manifest.MF").read_text().strip().removeprefix("version=")
        print(notes(sections, version, SETUP + RUNTIME))
