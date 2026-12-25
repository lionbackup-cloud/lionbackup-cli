#!/bin/sh
# Authenticode signing of the Windows binaries a release build left in
# /build/out (scripts/build-release.sh), after the release workflow compared
# two builds. The same script ships in every repo with a Windows .exe
# (lionbackup-client, lionbackup-wizard, fixpoint-client); keep the copies
# identical.
#
#   sh /build/src/scripts/sign-release.sh [<dir of the first, unsigned build>]
#
# WINDOWS_SIGNING says what happens, an Actions variable per server; unset
# fails, so a lost variable cannot ship an unsigned .exe:
#   off       the .exe ships unsigned
#   required  sign every .exe with Azure Artifact Signing (jsign), check the
#             signature, or fail; nothing unsigned ships by accident
# Signing needs SIGNING_ENDPOINT (e.g. weu.codesigning.azure.net),
# SIGNING_ACCOUNT, SIGNING_PROFILE, SIGNING_NAME (the program name Windows
# shows), SIGNING_URL and the app credentials AZURE_TENANT_ID, AZURE_CLIENT_ID
# and AZURE_CLIENT_SECRET, which jsign reads from the environment.
#
# A signature carries a timestamp, so the signed bytes differ on every run.
# The build stays reproducible all the same: SHA256SUMS.unsigned keeps the
# sums of the files as built, and the signature taken from a published .exe
# and attached to a rebuilt one gives the published file again. With the
# first build's directory as argument, that is checked here for every .exe.
set -eu

SRC=/build/src
OUT=/build/out
FIRST="${1:-}"
# Root of both the Artifact Signing certificates and Microsoft's timestamp
# authority, pinned: SHA-256 fingerprint
# 5367f20c7ade0e2bca790915056d086b720c33c1fa2a2661acf787e3292e1270.
ROOT="${SRC}/scripts/signing/microsoft-identity-verification-root-2020.pem"
TSA_URL=http://timestamp.acs.microsoft.com
PUBLISHER="72IT GmbH"

fatal() {
    echo "FATAL: $*" >&2
    exit 1
}

cd "${OUT}"
[ -f SHA256SUMS ] || fatal "no SHA256SUMS in ${OUT}; run scripts/build-release.sh first"
[ ! -e SHA256SUMS.unsigned ] || fatal "${OUT} holds SHA256SUMS.unsigned already: signed twice?"
cp SHA256SUMS SHA256SUMS.unsigned

case "${WINDOWS_SIGNING:-}" in
    off)
        echo "NOTICE: Windows signing is off on this server; the .exe ships unsigned."
        exit 0
        ;;
    required) ;;
    "") fatal "WINDOWS_SIGNING is not set: the repo's Actions variable must say off or required" ;;
    *) fatal "WINDOWS_SIGNING is '${WINDOWS_SIGNING}', not off or required" ;;
esac

for name in SIGNING_ENDPOINT SIGNING_ACCOUNT SIGNING_PROFILE SIGNING_NAME SIGNING_URL \
    AZURE_TENANT_ID AZURE_CLIENT_ID AZURE_CLIENT_SECRET; do
    eval "value=\${${name}:-}"
    [ -n "${value}" ] || fatal "${name} is not set, and WINDOWS_SIGNING is required"
done
[ -f "${ROOT}" ] || fatal "${ROOT} is missing"

# The names as build-release.sh listed them; nothing it did not build.
exes="$(awk '$2 ~ /\.exe$/ { print $2 }' SHA256SUMS)"
[ -n "${exes}" ] || fatal "SHA256SUMS lists no .exe"

work="$(mktemp -d)"
VERIFY="${work}/verify.txt"
SIGNATURE="${work}/signature.p7"
REATTACHED="${work}/reattached.exe"
trap 'rm -f "${VERIFY}" "${SIGNATURE}" "${REATTACHED}"; rmdir "${work}"' EXIT

# One call for all files: each call costs an extra round trip to the service.
# shellcheck disable=SC2086 # the list splits on purpose
jsign --storetype TRUSTEDSIGNING \
    --keystore "${SIGNING_ENDPOINT}" \
    --alias "${SIGNING_ACCOUNT}/${SIGNING_PROFILE}" \
    --alg SHA-256 \
    --tsaurl "${TSA_URL}" --tsmode RFC3161 --tsretries 3 --tsretrywait 10 \
    --name "${SIGNING_NAME}" --url "${SIGNING_URL}" \
    ${exes}

for exe in ${exes}; do
    # A valid chain up to the pinned root, for the signature and for its
    # timestamp. osslsigncode exits 0 even when the timestamp fails, so the
    # verdicts are read from its report. No revocation check (-ignore-crl):
    # this signature is minutes old, and Microsoft serves its CRLs with a
    # content type OpenSSL refuses, which fails the timestamp.
    osslsigncode verify -ignore-crl -in "${exe}" -CAfile "${ROOT}" -TSA-CAfile "${ROOT}" > "${VERIFY}" 2>&1 \
        || { cat "${VERIFY}" >&2; fatal "${exe}: the signature does not verify"; }
    grep -q "^Signature verification: ok$" "${VERIFY}" \
        || { cat "${VERIFY}" >&2; fatal "${exe}: the signature does not verify"; }
    grep -q "^Timestamp Server Signature verification: ok$" "${VERIFY}" \
        || { cat "${VERIFY}" >&2; fatal "${exe}: the signature has no valid timestamp"; }
    grep -Eq "Subject: .*/O=${PUBLISHER}(/|$)" "${VERIFY}" \
        || { cat "${VERIFY}" >&2; fatal "${exe}: not signed by ${PUBLISHER}"; }
    echo "${exe}: signed by ${PUBLISHER},$(grep -m1 'Timestamp time: ' "${VERIFY}" | sed 's/^[[:space:]]*/ /')"

    # Signed = as built + signature: the published .exe can be checked against a rebuild.
    if [ -n "${FIRST}" ]; then
        osslsigncode extract-signature -in "${exe}" -out "${SIGNATURE}" > /dev/null
        # attach-signature checks the result, against the pinned root as well;
        # its failed CRL downloads (see above) are noise unless it fails.
        osslsigncode attach-signature -CAfile "${ROOT}" -TSA-CAfile "${ROOT}" \
            -sigin "${SIGNATURE}" -in "${FIRST}/${exe}" -out "${REATTACHED}" > "${VERIFY}" 2>&1 \
            || { cat "${VERIFY}" >&2; fatal "${exe}: its signature does not attach to the first build"; }
        cmp -s "${REATTACHED}" "${exe}" \
            || fatal "${exe}: its signature on the first build does not give the signed file"
        rm -f "${SIGNATURE}" "${REATTACHED}"
    fi
done

# The sums of what ships, in build-release.sh's order.
names="$(awk '{ print $2 }' SHA256SUMS.unsigned)"
# shellcheck disable=SC2086 # the list splits on purpose
sha256sum ${names} > SHA256SUMS
for f in ${names}; do
    sha256sum "${f}" > "${f}.sha256"
done
sha256sum -c SHA256SUMS
