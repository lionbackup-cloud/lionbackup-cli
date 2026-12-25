#!/usr/bin/env python3
"""Put the Linux packages of a release build into the package repositories on Forgejo.

A copy of lionbackup-client's scripts/publish-packages.py with its own NAME:
the CLI's packages live in the client's repositories, so customers who set up
pkg.lionbackup.cloud for the client install the CLI from the same source.
Everything here reads, uploads and deletes only NAME's versions; the RPM
staging placeholder below is shared and never removed. A fix to the Forgejo
workarounds belongs into both copies.

The repositories belong to the bot user REPO_OWNER (lionbackup-linux), one per
format, each with two channels:

  staging  the build job uploads here, release.yml's install test installs from
           here on every supported distribution, `unstage` empties it again
           (this version and older leftovers; a newer run's files stay);
  stable   what customers use (https://pkg.lionbackup.cloud): the publish job
           uploads the same bytes here once the install test passed.

Forgejo signs the repository metadata with the owner's key, and the RPMs
themselves on upload (?sign=true). That rewrites an RPM's signature header,
nothing else, so an RPM is compared without it.

Forgejo 17 deletes the RPM metadata of every group as soon as one group holds
no package any more; the files stay, but dnf and zypper find nothing (26.11.2026,
after `unstage` emptied staging). So RPM staging keeps a placeholder package
(ANCHOR) that nothing removes, and every action ends by checking that each
channel holding packages still serves its index.

  publish-packages.py stage   --dist /build/out   # upload into staging (leftovers replaced)
  publish-packages.py release --dist /build/out   # upload into stable, verify, prune old versions
  publish-packages.py unstage --version X.Y.Z     # empty staging up to this version

Environment: GITHUB_SERVER_URL, REPO_OWNER, REPO_USER and REPO_TOKEN (the bot's
write:package token; the job token cannot write packages).
"""

from __future__ import annotations

import argparse
import base64
import gzip
import hashlib
import io
import json
import os
import re
import subprocess
import sys
import tarfile
import tempfile
import urllib.error
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET
from dataclasses import dataclass
from pathlib import Path
from typing import Any, NoReturn

NAME: str = "lionbackup-cli"
STAGING: str = "staging"
STABLE: str = "stable"
# Versions kept in stable; older ones are removed after each release.
KEEP: int = 10
Version = tuple[int, int, int]
# The placeholder that keeps RPM staging from ever being empty (see above).
# Built with nfpm in the toolchain image, the same bytes every time, so its
# upload answers 409 once it is there.
ANCHOR: str = "lionbackup-staging-anchor"
ANCHOR_NFPM: str = """\
name: lionbackup-staging-anchor
arch: all
platform: linux
version: 1.0.0
release: 1
maintainer: lionbackup <devops@lionbackup.de>
license: MIT
description: |-
  Placeholder of the lionbackup RPM staging channel
  Keeps the channel from being empty, which would make Forgejo delete the RPM
  metadata of every channel. Not for installation.
rpm:
  buildhost: lionbackup
"""


def fail(message: str) -> NoReturn:
    print(f"FATAL: {message}", file=sys.stderr)
    sys.exit(1)


@dataclass(frozen=True)
class Format:
    """One package format: its file from build-release.sh and its Forgejo paths."""

    kind: str  # Forgejo package type

    def file(self, version: str) -> str:
        return {
            "debian": f"{NAME}_{version}-1_amd64.deb",
            "rpm": f"{NAME}-{version}-1.x86_64.rpm",
            "alpine": f"{NAME}-{version}-r1.x86_64.apk",
            "arch": f"{NAME}-{version}-1-x86_64.pkg.tar.zst",
        }[self.kind]

    def package_version(self, version: str) -> str:
        """The version Forgejo files the package under."""
        return f"{version}-r1" if self.kind == "alpine" else f"{version}-1"

    def upload_path(self, channel: str) -> str:
        return {
            "debian": f"debian/pool/{channel}/main/upload",
            "rpm": f"rpm/{channel}/upload?sign=true",
            "alpine": f"alpine/{channel}/main",
            "arch": f"arch/{channel}",
        }[self.kind]

    def delete_path(self, channel: str, package_version: str) -> str:
        return {
            "debian": f"debian/pool/{channel}/main/{NAME}/{package_version}/amd64",
            "rpm": f"rpm/{channel}/package/{NAME}/{package_version}/x86_64",
            "alpine": f"alpine/{channel}/main/x86_64/{NAME}-{package_version}.apk",
            "arch": f"arch/{channel}/{NAME}/{package_version}/x86_64",
        }[self.kind]

    def file_path(self, channel: str, package_version: str) -> str:
        """Where a client downloads one version's package from one channel."""
        return {
            "debian": f"debian/pool/{channel}/main/{NAME}_{package_version}_amd64.deb",
            "rpm": f"rpm/{channel}/package/{NAME}/{package_version}/x86_64",
            "alpine": f"alpine/{channel}/main/x86_64/{NAME}-{package_version}.apk",
            "arch": f"arch/{channel}/x86_64/{NAME}-{package_version}-x86_64.pkg.tar.zst",
        }[self.kind]

    def index_path(self, channel: str) -> str:
        """The index a client reads first."""
        return {
            "debian": f"debian/dists/{channel}/InRelease",
            "rpm": f"rpm/{channel}/repodata/repomd.xml",
            "alpine": f"alpine/{channel}/main/x86_64/APKINDEX.tar.gz",
            "arch": f"arch/{channel}/x86_64/lionbackup.db",
        }[self.kind]


FORMATS: tuple[Format, ...] = (Format("debian"), Format("rpm"), Format("alpine"), Format("arch"))


class Registry:
    def __init__(self, server: str, owner: str, user: str, token: str) -> None:
        self.server: str = server.rstrip("/")
        self.owner: str = owner
        self.base: str = f"{self.server}/api/packages/{owner}"
        self.auth: str = "Basic " + base64.b64encode(f"{user}:{token}".encode()).decode()

    def request(
        self, method: str, url: str, body: bytes | None = None, auth: bool = True, timeout: int = 300
    ) -> tuple[int, bytes]:
        request: urllib.request.Request = urllib.request.Request(url, data=body, method=method)
        if auth:
            request.add_header("Authorization", self.auth)
        if body is not None:
            request.add_header("Content-Type", "application/octet-stream")
        try:
            with urllib.request.urlopen(request, timeout=timeout) as response:
                return response.status, response.read()
        except urllib.error.HTTPError as error:
            return error.code, error.read()

    def public(self, path: str) -> bytes:
        """A repository file as a client fetches it: anonymous."""
        status: int
        data: bytes
        status, data = self.request("GET", f"{self.base}/{path}", auth=False)
        if status != 200:
            fail(f"GET {self.base}/{path}: HTTP {status}")
        return data

    def status(self, path: str) -> int:
        """The HTTP status of an anonymous GET, without reading the body."""
        request: urllib.request.Request = urllib.request.Request(f"{self.base}/{path}")
        try:
            with urllib.request.urlopen(request, timeout=120) as response:
                return response.status
        except urllib.error.HTTPError as error:
            return error.code

    def upload(self, fmt: Format, channel: str, file: Path) -> int:
        status: int
        data: bytes
        status, data = self.request("PUT", f"{self.base}/{fmt.upload_path(channel)}", file.read_bytes(), timeout=600)
        if status not in (200, 201, 409):
            fail(f"upload {file.name} to {fmt.kind}/{channel}: HTTP {status}: {data.decode(errors='replace')}")
        return status

    def delete(self, fmt: Format, channel: str, package_version: str) -> bool:
        """Remove one version's file from one channel; False if it was not there."""
        status: int
        data: bytes
        status, data = self.request("DELETE", f"{self.base}/{fmt.delete_path(channel, package_version)}")
        if status == 404:
            return False
        if status not in (200, 204):
            fail(f"delete {fmt.kind}/{channel} {package_version}: HTTP {status}: {data.decode(errors='replace')}")
        return True

    def versions(self, fmt: Format) -> list[str]:
        """Every version of the package this owner holds in one format, any channel."""
        found: list[str] = []
        for page in range(1, 41):
            query: str = urllib.parse.urlencode({"type": fmt.kind, "q": NAME, "limit": 50, "page": page})
            status: int
            data: bytes
            status, data = self.request("GET", f"{self.server}/api/v1/packages/{self.owner}?{query}")
            if status != 200:
                fail(f"list {fmt.kind} packages of {self.owner}: HTTP {status}: {data.decode(errors='replace')}")
            entries: list[dict[str, Any]] = json.loads(data)
            found += [entry["version"] for entry in entries if entry.get("name") == NAME]
            if len(entries) < 50:
                break
        return found


def semver(package_version: str) -> Version | None:
    match: re.Match[str] | None = re.match(r"(\d+)\.(\d+)\.(\d+)(?:-|$)", package_version)
    return (int(match[1]), int(match[2]), int(match[3])) if match else None


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def rpm_without_signature(data: bytes) -> bytes:
    """An RPM after its lead and signature header: the header and payload nobody re-signs."""
    lead: int = 96
    if len(data) < lead + 16 or data[lead : lead + 3] != b"\x8e\xad\xe8":
        fail("not an RPM: no signature header after the lead")
    count: int = int.from_bytes(data[lead + 8 : lead + 12], "big")
    size: int = int.from_bytes(data[lead + 12 : lead + 16], "big")
    end: int = lead + 16 + 16 * count + size
    end += -end % 8  # the signature header is padded to 8 bytes
    return data[end:]


def verify_debian(registry: Registry, channel: str, version: str, local: bytes) -> None:
    fmt: Format = Format("debian")
    index: str = registry.public(f"debian/dists/{channel}/main/binary-amd64/Packages").decode()
    listed: list[str] = []
    found: bool = False
    for stanza in index.split("\n\n"):
        fields: dict[str, str] = dict(
            (line.split(":", 1)[0], line.split(":", 1)[1].strip()) for line in stanza.splitlines() if ":" in line
        )
        if fields.get("Package") != NAME:
            continue
        listed.append(fields.get("Version", ""))
        if fields.get("Version") == fmt.package_version(version):
            if fields.get("SHA256") != sha256(local):
                fail(f"debian/{channel}: {NAME} {version} differs from this build")
            found = True
    if not found:
        fail(f"debian/{channel}: {NAME} {version} is not in the index")
    # A version removed without a rebuild stays listed, and apt gets a 404 for it.
    stale: list[str] = sorted(set(listed) - set(registry.versions(fmt)))
    if stale:
        fail(f"debian/{channel}: the index still lists removed versions {stale}")


def verify_rpm(registry: Registry, channel: str, version: str, local: bytes) -> None:
    ns: dict[str, str] = {"repo": "http://linux.duke.edu/metadata/repo", "common": "http://linux.duke.edu/metadata/common"}
    repomd: ET.Element = ET.fromstring(registry.public(f"rpm/{channel}/repodata/repomd.xml"))
    primary_href: str | None = None
    for data in repomd.findall("repo:data", ns):
        if data.get("type") == "primary":
            location: ET.Element | None = data.find("repo:location", ns)
            primary_href = location.get("href") if location is not None else None
    if not primary_href:
        fail(f"rpm/{channel}: no primary metadata in repomd.xml")
    primary: ET.Element = ET.fromstring(gzip.decompress(registry.public(f"rpm/{channel}/{primary_href}")))
    for package in primary.findall("common:package", ns):
        name: ET.Element | None = package.find("common:name", ns)
        ver: ET.Element | None = package.find("common:version", ns)
        if name is None or name.text != NAME or ver is None or ver.get("ver") != version or ver.get("rel") != "1":
            continue
        location = package.find("common:location", ns)
        checksum: ET.Element | None = package.find("common:checksum", ns)
        if location is None or checksum is None or checksum.get("type") != "sha256":
            fail(f"rpm/{channel}: {NAME} {version} has no location or sha256 in the index")
        published: bytes = registry.public(f"rpm/{channel}/{location.get('href')}")
        if sha256(published) != checksum.text:
            fail(f"rpm/{channel}: {NAME} {version} does not match its own index")
        if rpm_without_signature(published) != rpm_without_signature(local):
            fail(f"rpm/{channel}: {NAME} {version} differs from this build beyond the signature")
        return
    fail(f"rpm/{channel}: {NAME} {version} is not in the index")


def verify_alpine(registry: Registry, channel: str, version: str, local: bytes) -> None:
    fmt: Format = Format("alpine")
    # The signed index is two gzip streams (signature, index); apk reads them as one tar.
    archive: bytes = gzip.decompress(registry.public(f"alpine/{channel}/main/x86_64/APKINDEX.tar.gz"))
    index: str = ""
    with tarfile.open(fileobj=io.BytesIO(archive), mode="r:", ignore_zeros=True) as tar:
        for member in tar:
            if member.name == "APKINDEX":
                extracted = tar.extractfile(member)
                index = extracted.read().decode() if extracted else ""
    wanted: str = fmt.package_version(version)
    if not any(
        f"\nP:{NAME}\n" in f"\n{stanza}\n" and f"\nV:{wanted}\n" in f"\n{stanza}\n" for stanza in index.split("\n\n")
    ):
        fail(f"alpine/{channel}: {NAME} {wanted} is not in the index")
    if sha256(registry.public(f"alpine/{channel}/main/x86_64/{NAME}-{wanted}.apk")) != sha256(local):
        fail(f"alpine/{channel}: {NAME} {wanted} differs from this build")


def verify_arch(registry: Registry, channel: str, version: str, local: bytes) -> None:
    """The file, and a database that offers this version or a newer one.

    Forgejo's pacman database lists one version per package: the one Forgejo
    created last (at its first upload, into staging), not the highest. Releases
    come in ascending order, so that is this one; a re-run of an older release
    finds a newer one there, which is fine. An older one would mean pacman
    users do not get this release.
    """
    fmt: Format = Format("arch")
    wanted: str = fmt.package_version(version)
    if sha256(registry.public(f"arch/{channel}/x86_64/{NAME}-{wanted}-x86_64.pkg.tar.zst")) != sha256(local):
        fail(f"arch/{channel}: {NAME} {wanted} differs from this build")
    offered: list[str] = []
    with tarfile.open(fileobj=io.BytesIO(registry.public(f"arch/{channel}/x86_64/lionbackup.db")), mode="r:*") as tar:
        for member in tar:
            name: str = member.name.rstrip("/")
            if name.startswith(f"{NAME}-") and name.endswith("/desc"):
                offered.append(name[len(NAME) + 1 : -len("/desc")])
    if len(offered) != 1:
        fail(f"arch/{channel}: the database lists {NAME} as {offered or 'missing'}")
    if (semver(offered[0]) or (0, 0, 0)) < (semver(wanted) or (0, 0, 0)):
        fail(f"arch/{channel}: the database offers {NAME} {offered[0]}, older than {wanted}")


VERIFY = {"debian": verify_debian, "rpm": verify_rpm, "alpine": verify_alpine, "arch": verify_arch}


def built(dist: Path) -> tuple[str, dict[str, Path]]:
    """The build's version and package files, checked against SHA256SUMS-packages."""
    version: str = (dist / "VERSION").read_text().strip()
    if semver(version) is None:
        fail(f"VERSION {version} is not X.Y.Z")
    sums: dict[str, str] = {}
    for line in (dist / "SHA256SUMS-packages").read_text().splitlines():
        digest, name = line.split(maxsplit=1)
        sums[name.lstrip("*")] = digest
    files: dict[str, Path] = {}
    for fmt in FORMATS:
        file: Path = dist / fmt.file(version)
        if sums.get(file.name) != sha256(file.read_bytes()):
            fail(f"{file.name} is missing or does not match SHA256SUMS-packages")
        files[fmt.kind] = file
    return version, files


def ensure_rpm_anchor(registry: Registry) -> None:
    """Put the placeholder into RPM staging unless it is there (409)."""
    with tempfile.TemporaryDirectory() as tmp:
        config: Path = Path(tmp) / "anchor.yaml"
        config.write_text(ANCHOR_NFPM)
        target: Path = Path(tmp) / f"{ANCHOR}.rpm"
        subprocess.run(
            ["nfpm", "package", "--config", str(config), "--packager", "rpm", "--target", str(target)],
            check=True,
            stdout=subprocess.DEVNULL,
            env={**os.environ, "SOURCE_DATE_EPOCH": "1795564800"},
        )
        if registry.upload(Format("rpm"), STAGING, target) != 409:
            print(f"rpm/{STAGING}: placed {ANCHOR}, which keeps the channel from being empty")


def check_indexes(registry: Registry, channel: str) -> None:
    """Every format that holds a package in this channel serves its index too.

    Catches Forgejo dropping a channel's metadata while the packages stay (the
    RPM case above), which no install test of the other channel would see.
    """
    for fmt in FORMATS:
        holds: bool = any(registry.status(fmt.file_path(channel, v)) == 200 for v in registry.versions(fmt))
        if not holds:
            continue
        status: int = registry.status(fmt.index_path(channel))
        if status != 200:
            fail(
                f"{fmt.kind}/{channel} holds packages, but its index answers HTTP {status}: "
                "Forgejo dropped the metadata; an upload into that channel rebuilds it"
            )


def stage(registry: Registry, dist: Path) -> None:
    version: str
    files: dict[str, Path]
    version, files = built(dist)
    # First, so the replacement below cannot empty RPM staging either.
    ensure_rpm_anchor(registry)
    for fmt in FORMATS:
        file: Path = files[fmt.kind]
        if registry.upload(fmt, STAGING, file) == 409:
            # A leftover of an earlier run of this version: staging is ours to replace.
            print(f"{fmt.kind}/{STAGING}: replacing an earlier upload of {version}")
            registry.delete(fmt, STAGING, fmt.package_version(version))
            if registry.upload(fmt, STAGING, file) == 409:
                fail(f"{fmt.kind}/{STAGING}: {file.name} is still there after deleting it")
        VERIFY[fmt.kind](registry, STAGING, version, file.read_bytes())
        print(f"{fmt.kind}/{STAGING}: {file.name}")
    check_indexes(registry, STAGING)


def release(registry: Registry, dist: Path) -> None:
    version: str
    files: dict[str, Path]
    version, files = built(dist)
    for fmt in FORMATS:
        file: Path = files[fmt.kind]
        # Old versions go first, the upload after: Forgejo rebuilds a Debian
        # index on every upload, but not when a delete removes a version's last
        # file (Forgejo 17), which every removal here does. So the upload drops
        # them from the index.
        known: list[str] = sorted(
            {v for v in registry.versions(fmt) if semver(v) is not None} | {fmt.package_version(version)},
            key=lambda v: semver(v) or (0, 0, 0),
        )
        for old in known[:-KEEP]:
            if registry.delete(fmt, STABLE, old):
                print(f"{fmt.kind}/{STABLE}: removed {old} (keeping the newest {KEEP})")
        if registry.upload(fmt, STABLE, file) == 409:
            # Published by an earlier run of this release: only if it is this build.
            print(f"{fmt.kind}/{STABLE}: {version} is there already; comparing")
        VERIFY[fmt.kind](registry, STABLE, version, file.read_bytes())
        print(f"{fmt.kind}/{STABLE}: {file.name}")
    check_indexes(registry, STABLE)


def unstage(registry: Registry, version: str) -> None:
    upto: Version | None = semver(version)
    if upto is None:
        fail(f"--version {version} is not X.Y.Z")
    # Before the removals: a staging channel set up before the placeholder
    # existed would empty here and take stable's RPM metadata with it.
    ensure_rpm_anchor(registry)
    for fmt in FORMATS:
        for package_version in registry.versions(fmt):
            number: Version | None = semver(package_version)
            # Newer versions belong to a run still going (one runner slot, interleaved jobs).
            if number is not None and number <= upto and registry.delete(fmt, STAGING, package_version):
                print(f"{fmt.kind}/{STAGING}: removed {package_version}")
    check_indexes(registry, STABLE)


def main() -> None:
    parser: argparse.ArgumentParser = argparse.ArgumentParser(description="Publish the Linux packages on Forgejo.")
    parser.add_argument("action", choices=("stage", "release", "unstage"))
    parser.add_argument("--dist", type=Path, default=Path("/build/out"))
    parser.add_argument("--version", default="", help="unstage: the release's X.Y.Z")
    args: argparse.Namespace = parser.parse_args()

    owner: str = os.environ.get("REPO_OWNER", "")
    user: str = os.environ.get("REPO_USER", "")
    token: str = os.environ.get("REPO_TOKEN", "")
    if not token:
        fail("secret REPO_TOKEN is not set (forgejo_publish_cli issues it)")
    if not owner or user != owner:
        fail(f"REPO_USER '{user}' is not the repository owner REPO_OWNER '{owner}'")
    registry: Registry = Registry(os.environ["GITHUB_SERVER_URL"], owner, user, token)
    if args.action == "stage":
        stage(registry, args.dist)
    elif args.action == "release":
        release(registry, args.dist)
    else:
        unstage(registry, args.version)


if __name__ == "__main__":
    main()
