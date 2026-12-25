#!/bin/sh
# Installs lionbackup-cli from a package repository the way the README tells
# customers to, on whatever distribution this container runs, then checks and
# removes it. release.yml runs it in one container per supported distribution
# release (job `install`) against the staging channel before a release goes out.
#
#   sh install-test.sh <repository base> <channel> <version>
#
#   <repository base>  https://git.<env>.lionbackup.cloud/api/packages/lionbackup-linux
#                      or https://pkg.<env>.lionbackup.cloud (same layout)
#   <channel>          staging (release.yml) or stable (what customers use)
#   <version>          X.Y.Z that `lionbackup-cli --version` must report
#
# Needs root and curl. Every repository is signed by Forgejo's key for the
# owner, and every package manager here checks it: apt (Signed-By), dnf and
# zypper (repo_gpgcheck plus gpgcheck: Forgejo signs the RPMs as well), apk
# (the key in /etc/apk/keys) and pacman (SigLevel = Required).
set -eu

base="${1:?usage: install-test.sh <repository base> <channel> <version>}"
channel="${2:?usage: install-test.sh <repository base> <channel> <version>}"
version="${3:?usage: install-test.sh <repository base> <channel> <version>}"
base="${base%/}"

fail() {
    echo "FATAL: $*" >&2
    exit 1
}
step() { echo "--- $*"; }
# Network steps get three tries, 10 s apart: one DNS hiccup in the runner's
# network failed the whole v0.3.2 release in prod (26.11.2026). Each of them is
# safe to repeat.
retry() {
    n=1
    until "$@"; do
        [ "${n}" -lt 3 ] || return 1
        echo "retrying in 10 s: $*" >&2
        n=$((n + 1))
        sleep 10
    done
}

[ "$(id -u)" = 0 ] || fail "run as root"
command -v curl >/dev/null || fail "curl missing"
[ -r /etc/os-release ] && . /etc/os-release
echo "Distribution: ${PRETTY_NAME:-unknown}"

rpm_repo_file() { # <file>: the .repo file for dnf and zypper
    cat > "$1" <<EOF
[lionbackup]
name=lionbackup
baseurl=${base}/rpm/${channel}
enabled=1
gpgcheck=1
repo_gpgcheck=1
gpgkey=${base}/rpm/repository.key
EOF
}

if command -v apt-get >/dev/null; then
    export DEBIAN_FRONTEND=noninteractive
    step "apt: key, sources, install"
    install -d -m 0755 /etc/apt/keyrings
    retry curl -fsSL "${base}/debian/repository.key" -o /etc/apt/keyrings/lionbackup.asc
    cat > /etc/apt/sources.list.d/lionbackup.sources <<EOF
Types: deb
URIs: ${base}/debian
Suites: ${channel}
Components: main
Signed-By: /etc/apt/keyrings/lionbackup.asc
EOF
    retry apt-get update -q
    retry apt-get install -y -q lionbackup-cli
    remove() { apt-get purge -y -q lionbackup-cli; }
elif command -v zypper >/dev/null; then
    # zypper before dnf: some SUSE images carry a dnf too.
    step "zypper: repo, key, install"
    rpm_repo_file /etc/zypp/repos.d/lionbackup.repo
    # zypper imports the key from gpgkey= itself; a customer confirms its
    # fingerprint at this point. `rpm --import` cannot: rpm 4.20 (SUSE 16)
    # wants a line break after the armor's last line, and Forgejo sends none.
    retry zypper --non-interactive --gpg-auto-import-keys refresh --repo lionbackup
    retry zypper --non-interactive install --repo lionbackup lionbackup-cli
    remove() { rpm -e lionbackup-cli; }
elif command -v dnf >/dev/null || command -v yum >/dev/null; then
    step "dnf: key, repo, install"
    dnf="$(command -v dnf || command -v yum)"
    retry curl -fsSL "${base}/rpm/repository.key" -o /tmp/lionbackup-rpm.key
    rpm --import /tmp/lionbackup-rpm.key
    rpm_repo_file /etc/yum.repos.d/lionbackup.repo
    # Only this repository: the package needs nothing from the distribution's.
    retry "${dnf}" -y --repo=lionbackup install lionbackup-cli
    remove() { rpm -e lionbackup-cli; }
elif command -v apk >/dev/null; then
    step "apk: key, repository, install"
    # The key keeps the name the index signature names (Content-Disposition).
    (cd /etc/apk/keys && retry curl -fsSLOJ "${base}/alpine/key")
    echo "${base}/alpine/${channel}/main" >> /etc/apk/repositories
    retry apk update
    retry apk add lionbackup-cli
    remove() { apk del lionbackup-cli; }
elif command -v pacman >/dev/null; then
    step "pacman: key, repository, install"
    pacman-key --init >/dev/null
    retry curl -fsSL "${base}/arch/repository.key" -o /tmp/lionbackup-arch.key
    pacman-key --add /tmp/lionbackup-arch.key
    fpr="$(gpg --with-colons --show-keys /tmp/lionbackup-arch.key | awk -F: '$1 == "fpr" { print $10; exit }')"
    [ -n "${fpr}" ] || fail "no fingerprint in ${base}/arch/repository.key"
    pacman-key --lsign-key "${fpr}"
    cat >> /etc/pacman.conf <<EOF

[lionbackup]
SigLevel = Required
Server = ${base}/arch/${channel}/\$arch
EOF
    retry pacman -Sy --noconfirm lionbackup/lionbackup-cli
    remove() { pacman -R --noconfirm lionbackup-cli; }
else
    fail "no known package manager (apt-get, zypper, dnf, yum, apk, pacman)"
fi

step "checks"
[ -x /usr/bin/lionbackup-cli ] || fail "/usr/bin/lionbackup-cli is missing"
# Resolved: on Arch /usr/sbin is a link to /usr/bin and comes first in PATH.
found="$(command -v lionbackup-cli || echo missing)"
[ "$(readlink -f "${found}")" = "$(readlink -f /usr/bin/lionbackup-cli)" ] \
    || fail "lionbackup-cli in PATH is ${found}, not /usr/bin/lionbackup-cli"
# "Version: X.Y.Z (YYYY-MM-DD)", the date being the release commit's.
got="$(lionbackup-cli --version)" || fail "--version failed"
printf '%s\n' "${got}" | grep -Eq "^Version: ${version}( |$)" \
    || fail "--version says '${got}', expected a line 'Version: ${version}'"
found=""
for f in /usr/share/doc/lionbackup-cli/copyright /usr/share/licenses/lionbackup-cli/LICENSE.md; do
    [ -s "${f}" ] && found="${f}"
done
[ -n "${found}" ] || fail "no licence file installed"
[ -s /usr/share/bash-completion/completions/lionbackup-cli ] || fail "no bash completion installed"
lionbackup-cli --help >/dev/null || fail "--help failed"

step "remove"
remove
[ ! -e /usr/bin/lionbackup-cli ] || fail "/usr/bin/lionbackup-cli is still there after removal"

echo "OK: lionbackup-cli ${version} installs, runs and uninstalls on ${PRETTY_NAME:-this system}"
