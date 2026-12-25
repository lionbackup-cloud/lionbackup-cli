#!/usr/bin/env python3
"""Publish the release built by scripts/build-release.sh and signed by
scripts/sign-release.sh, from the release workflow.

Releases are immutable: a published one is never changed. The assets go into a
draft first, which is published only once each one is there in full, so
`releases/download/latest/` never points at an incomplete release; the public
files are then compared with this build, and a mismatch turns the release back
into a draft. A re-run against a published release only compares its
SHA256SUMS.unsigned with this build's: the sums of the files as built, since
a signature differs on every run.

The notes take every CHANGELOG section since the previous release tag on this
server: a promotion to prod tags only its newest version.

  publish-release.py --dist /build/out --changelog CHANGELOG.md
  publish-release.py --dry-run    # can the job token write releases?
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import sys
import urllib.error
import urllib.request
import uuid
from pathlib import Path
from typing import TYPE_CHECKING, Any, NoReturn

if TYPE_CHECKING:
    from _hashlib import HASH

# The names download links and scripts point at: never rename them.
BINARIES: tuple[str, ...] = (
    "lionbackup-cli-linux-amd64",
    "lionbackup-cli-linux-arm64",
    "lionbackup-cli-windows-amd64.exe",
    "lionbackup-cli-darwin-arm64",
    "lionbackup-cli-darwin-amd64",
)
# The Linux packages (scripts/build-release.sh); the package repositories get
# the same files (scripts/publish-packages.py).
PACKAGES: tuple[str, ...] = (
    "lionbackup-cli_{v}-1_amd64.deb",
    "lionbackup-cli-{v}-1.x86_64.rpm",
    "lionbackup-cli-{v}-r1.x86_64.apk",
    "lionbackup-cli-{v}-1-x86_64.pkg.tar.zst",
)


def assets(version: str) -> tuple[str, ...]:
    return (
        *BINARIES,
        *(f"{name}.sha256" for name in BINARIES),
        "SHA256SUMS",
        "SHA256SUMS.unsigned",
        *(name.format(v=version) for name in PACKAGES),
        "SHA256SUMS-packages",
        # The notices of the Go libraries the binaries link; the packages carry
        # the same file, the bare binaries only have this one.
        "THIRD-PARTY-LICENSES.txt",
        "VERSION",
    )


Version = tuple[int, int, int]


class Forgejo:
    def __init__(self, server: str, repo: str, token: str) -> None:
        self.server: str = server.rstrip("/")
        self.repo: str = repo
        self.token: str = token

    def call(self, method: str, path: str, body: dict[str, Any] | None = None) -> tuple[int, Any]:
        data: bytes | None = json.dumps(body).encode() if body is not None else None
        request: urllib.request.Request = urllib.request.Request(
            f"{self.server}/api/v1/repos/{self.repo}{path}", data=data, method=method
        )
        request.add_header("Authorization", f"token {self.token}")
        request.add_header("Accept", "application/json")
        if data is not None:
            request.add_header("Content-Type", "application/json")
        try:
            with urllib.request.urlopen(request, timeout=120) as response:
                raw: bytes = response.read()
                return response.status, json.loads(raw) if raw else None
        except urllib.error.HTTPError as error:
            return error.code, error.read().decode(errors="replace")

    def must(self, method: str, path: str, body: dict[str, Any] | None = None) -> Any:
        status: int
        result: Any
        status, result = self.call(method, path, body)
        if status >= 300:
            fail(f"{method} {path}: HTTP {status}: {result}")
        return result

    def upload(self, release_id: int, file: Path) -> None:
        boundary: str = uuid.uuid4().hex
        head: bytes = (
            f"--{boundary}\r\n"
            f'Content-Disposition: form-data; name="attachment"; filename="{file.name}"\r\n'
            "Content-Type: application/octet-stream\r\n\r\n"
        ).encode()
        body: bytes = head + file.read_bytes() + f"\r\n--{boundary}--\r\n".encode()
        request: urllib.request.Request = urllib.request.Request(
            f"{self.server}/api/v1/repos/{self.repo}/releases/{release_id}/assets?name={file.name}",
            data=body,
            method="POST",
        )
        request.add_header("Authorization", f"token {self.token}")
        request.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
        try:
            with urllib.request.urlopen(request, timeout=600) as response:
                response.read()
        except urllib.error.HTTPError as error:
            fail(f"upload {file.name}: HTTP {error.code}: {error.read().decode(errors='replace')}")

    def sha256_of(self, url: str) -> str | None:
        """The SHA-256 of a public file, as anyone downloads it; None if it cannot be read.

        A timeout or a reset counts as unreadable too: after publishing, an
        unverified file must turn the release back into a draft, not crash.
        """
        request: urllib.request.Request = urllib.request.Request(url)
        digest: HASH = hashlib.sha256()
        try:
            with urllib.request.urlopen(request, timeout=600) as response:
                while chunk := response.read(1 << 20):
                    digest.update(chunk)
        except (urllib.error.URLError, OSError) as error:
            print(f"cannot read {url}: {error}", file=sys.stderr)
            return None
        return digest.hexdigest()

    def text_of(self, url: str) -> str | None:
        """A small public file's text, as anyone downloads it; None if it cannot be read."""
        try:
            with urllib.request.urlopen(urllib.request.Request(url), timeout=120) as response:
                return response.read().decode()
        except (urllib.error.URLError, OSError, UnicodeDecodeError) as error:
            print(f"cannot read {url}: {error}", file=sys.stderr)
            return None


def fail(message: str) -> NoReturn:
    print(f"FATAL: {message}", file=sys.stderr)
    sys.exit(1)


def beside_exe(sums: str) -> list[str]:
    """The lines of a SHA256SUMS for everything but the .exe, which signing changes."""
    return [line for line in sums.splitlines() if not line.endswith(".exe")]


def semver(text: str) -> Version | None:
    match: re.Match[str] | None = re.fullmatch(r"v?(\d+)\.(\d+)\.(\d+)", text)
    if match is None:
        return None
    return (int(match[1]), int(match[2]), int(match[3]))


def changelog_sections(changelog: Path, current: Version, since: Version | None) -> list[tuple[str, str]]:
    """Heading and text of `current` and of every version after `since`, in CHANGELOG order."""
    sections: list[tuple[str, str]] = []
    found: bool = False
    for match in re.finditer(
        r"^(## \[([^\]\n]*)\][^\n]*)\n(.*?)(?=^## \[|\Z)",
        changelog.read_text(encoding="utf-8"),
        re.MULTILINE | re.DOTALL,
    ):
        number: Version | None = semver(match[2])
        if number == current:
            found = True
        elif number is None or since is None or not since < number < current:
            continue
        sections.append((match[1], match[3].strip()))
    if not found:
        fail(f"no '## [{'.'.join(map(str, current))}]' section in {changelog}")
    return sections


def release_notes(changelog: Path, current: Version, since: Version | None) -> str:
    sections: list[tuple[str, str]] = changelog_sections(changelog, current, since)
    notes: str = (
        sections[0][1]
        if len(sections) == 1
        else "\n\n".join(f"{heading}\n\n{text}" for heading, text in sections)
    )
    # Set from release.yml's `toolchain` job; the notes are immutable, so no placeholder.
    toolchain: str = os.environ.get("LIONBACKUP_CLI_TOOLCHAIN", "")
    if not toolchain:
        fail("LIONBACKUP_CLI_TOOLCHAIN is not set (release.yml, job toolchain)")
    server: str = os.environ["GITHUB_SERVER_URL"].rstrip("/")
    run: str = f"{server}/{os.environ['GITHUB_REPOSITORY']}/actions/runs/{os.environ.get('GITHUB_RUN_NUMBER', '')}"
    return (
        f"{notes}\n\n"
        "The Linux packages (deb, rpm, apk, Arch Linux) also come from the package repositories "
        "of lionbackup-client, see *Installation* in the README; `SHA256SUMS-packages` lists their "
        "checksums. `THIRD-PARTY-LICENSES.txt` holds the licences of the libraries in the binaries.\n\n---\n"
        f"Built by {run} from {os.environ.get('GITHUB_SHA', '')} in `{toolchain}`. "
        "To rebuild it byte for byte, see *Reproducible builds* in the README.\n"
    )


def find_release(api: Forgejo, tag: str) -> dict[str, Any] | None:
    for page in range(1, 21):
        # Drafts included: the job token can write the repo.
        releases: list[dict[str, Any]] = api.must("GET", f"/releases?limit=50&page={page}")
        for release in releases:
            if release["tag_name"] == tag:
                return release
        if len(releases) < 50:
            break
    return None


def previous_tag(api: Forgejo, current: Version) -> Version | None:
    """The newest release tag below `current`; a tag, not a release, so one still being built counts."""
    older: list[Version] = []
    for page in range(1, 21):
        tags: list[dict[str, Any]] = api.must("GET", f"/tags?limit=50&page={page}")
        for tag in tags:
            number: Version | None = semver(tag["name"])
            if number is not None and number < current:
                older.append(number)
        if len(tags) < 50:
            break
    return max(older, default=None)


def dry_run(api: Forgejo) -> None:
    repo: dict[str, Any] = api.must("GET", "")
    if not repo.get("permissions", {}).get("push"):
        fail(f"the job token cannot write {api.repo}: a release would fail")
    print(f"ok: the job token can write {api.repo}")


def publish(api: Forgejo, dist: Path, changelog: Path) -> None:
    version: str = (dist / "VERSION").read_text().strip()
    tag: str = f"v{version}"
    current: Version | None = semver(version)
    if current is None:
        fail(f"VERSION {version} is not X.Y.Z")
    if os.environ.get("GITHUB_REF_NAME", tag) != tag:
        fail(f"tag {os.environ.get('GITHUB_REF_NAME')} does not match VERSION {version}")
    unsigned: Path = dist / "SHA256SUMS.unsigned"
    if not unsigned.is_file():
        fail(f"no {unsigned}: run scripts/sign-release.sh first")
    local_unsigned: str = unsigned.read_text()
    public: str = f"{api.server}/{api.repo}/releases/download/{tag}"
    files: tuple[str, ...] = assets(version)

    existing: dict[str, Any] | None = find_release(api, tag)
    if existing is not None and not existing["draft"]:
        names: list[str] = [asset["name"] for asset in existing.get("assets", [])]
        if len(names) != len(set(names)):
            fail(f"{tag} carries an asset name twice; fix it by hand")
        if not set(files) <= set(names):
            fail(f"{tag} is published but lacks {sorted(set(files) - set(names))}; fix it by hand")
        # Signed again in this run, the .exe differs; the build itself must not.
        if api.sha256_of(f"{public}/SHA256SUMS.unsigned") != hashlib.sha256(local_unsigned.encode()).hexdigest():
            fail(f"published {tag} differs from this build of the same commit")
        # Nor the sums downloads, the wizard and users check against, but for the .exe.
        published_sums: str | None = api.text_of(f"{public}/SHA256SUMS")
        if published_sums is None or beside_exe(published_sums) != beside_exe(local_unsigned):
            fail(f"the published SHA256SUMS of {tag} differs from this build of the same commit")
        print(f"{tag} is published and matches this build; nothing to do")
        return
    if existing is not None:
        print(f"dropping the unpublished draft of {tag}")
        api.must("DELETE", f"/releases/{existing['id']}")

    draft: dict[str, Any] = api.must(
        "POST",
        "/releases",
        {
            "tag_name": tag,
            "name": f"lionbackup-cli {version}",
            "body": release_notes(changelog, current, previous_tag(api, current)),
            "draft": True,
            "prerelease": False,
        },
    )
    for name in files:
        api.upload(draft["id"], dist / name)

    # The job token cannot read a draft's files back: Forgejo serves them only
    # with write access, and outside the API the token counts as a visitor. So
    # the draft is checked by name and size, and the bytes once they are public.
    uploaded: list[dict[str, Any]] = api.must("GET", f"/releases/{draft['id']}/assets")
    by_name: dict[str, dict[str, Any]] = {asset["name"]: asset for asset in uploaded}
    for name in files:
        asset: dict[str, Any] | None = by_name.get(name)
        if asset is None or asset["size"] != (dist / name).stat().st_size:
            fail(f"draft asset {name} missing or truncated; the draft stays unpublished")

    api.must("PATCH", f"/releases/{draft['id']}", {"draft": False})
    for name in files:
        if api.sha256_of(f"{public}/{name}") != hashlib.sha256((dist / name).read_bytes()).hexdigest():
            # Nothing that differs from this build stays public.
            api.must("PATCH", f"/releases/{draft['id']}", {"draft": True})
            fail(f"published {name} does not match this build; {tag} is a draft again")
    print(f"published {tag}: {public}/")


def main() -> None:
    parser: argparse.ArgumentParser = argparse.ArgumentParser(description="Publish the lionbackup-cli release on Forgejo.")
    parser.add_argument("--dist", type=Path, default=Path("/build/out"))
    parser.add_argument("--changelog", type=Path, default=Path("/build/src/CHANGELOG.md"))
    parser.add_argument("--dry-run", action="store_true")
    args: argparse.Namespace = parser.parse_args()

    token: str = (
        os.environ.get("RELEASE_TOKEN") or os.environ.get("FORGEJO_TOKEN") or os.environ.get("GITHUB_TOKEN") or ""
    )
    if not token:
        fail("no job token in RELEASE_TOKEN, FORGEJO_TOKEN or GITHUB_TOKEN")
    api: Forgejo = Forgejo(os.environ["GITHUB_SERVER_URL"], os.environ["GITHUB_REPOSITORY"], token)
    if args.dry_run:
        dry_run(api)
    else:
        publish(api, args.dist, args.changelog)


if __name__ == "__main__":
    main()
