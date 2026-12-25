#!/bin/sh
# The toolchain image for a tag (scripts/toolchain-tag.sh) on this Forgejo, by
# digest: <host>/lionbackup-packages/lionbackup-cli-toolchain:<tag>@<digest>.
# A tag not published yet is waited for while toolchain.yml builds it; with
# GITHUB_REPOSITORY and GITHUB_SHA set (as in a job) a failed or missing build
# of that commit ends the wait at once. Anonymous: package and repo are public.
#
#   GITHUB_SERVER_URL=https://git.dev.lionbackup.cloud sh scripts/toolchain-image.sh <tag> [wait minutes]
set -eu

tag="${1:?usage: toolchain-image.sh <tag> [wait minutes]}"
wait_minutes="${2:-120}"
server="${GITHUB_SERVER_URL:?GITHUB_SERVER_URL is not set}"
server="${server%/}"
repo=lionbackup-packages/lionbackup-cli-toolchain
started=$(date +%s)
deadline=$((started + wait_minutes * 60))

# The status of this commit's toolchain.yml run, newest first; empty if none.
toolchain_run() {
  wget -q -O - "${server}/api/v1/repos/${GITHUB_REPOSITORY}/actions/tasks?limit=50" \
    | sed 's/},{/}\n{/g' \
    | grep '"workflow_id":"toolchain.yml"' \
    | grep "\"head_sha\":\"${GITHUB_SHA}\"" \
    | sed -n '1s/.*"status":"\([a-z_]*\)".*/\1/p'
}

while :; do
  token="$(wget -q -O - "${server}/v2/token?scope=repository:${repo}:pull" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')"
  [ -n "${token}" ] || { echo "FATAL: no registry token from ${server}" >&2; exit 1; }
  # busybox wget prints the response headers with -S; a 404 is an answer here.
  headers="$(wget -S -q -O /dev/null \
    --header "Authorization: Bearer ${token}" \
    --header "Accept: application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json" \
    "${server}/v2/${repo}/manifests/${tag}" 2>&1 || true)"
  status="$(printf '%s\n' "${headers}" | awk '/^ *HTTP\//{code=$2} END{print code}')"
  case "${status}" in
    200)
      digest="$(printf '%s\n' "${headers}" | sed -n 's/^ *[Dd]ocker-[Cc]ontent-[Dd]igest: *\(sha256:[0-9a-f]*\).*/\1/p')"
      [ -n "${digest}" ] || { echo "FATAL: no digest for ${repo}:${tag}" >&2; exit 1; }
      echo "${server#https://}/${repo}:${tag}@${digest}"
      exit 0
      ;;
    404) ;;
    *)
      echo "FATAL: cannot tell whether ${repo}:${tag} exists (HTTP ${status:-none})" >&2
      exit 1
      ;;
  esac
  if [ -n "${GITHUB_REPOSITORY:-}" ] && [ -n "${GITHUB_SHA:-}" ]; then
    run="$(toolchain_run || true)"
    case "${run}" in
      failure | cancelled | skipped)
        echo "FATAL: toolchain.yml ended '${run}' for this commit; ${repo}:${tag} will not come" >&2
        exit 1
        ;;
      success)
        # Once more first: the run may have finished just after the lookup.
        if [ "${seen_success:-}" = yes ]; then
          echo "FATAL: toolchain.yml succeeded for this commit, but ${repo}:${tag} is not published" >&2
          exit 1
        fi
        seen_success=yes
        ;;
      "")
        # Scheduling takes a moment; after that, no run means none is coming.
        if [ "$(date +%s)" -ge $((started + 600)) ]; then
          echo "FATAL: ${repo}:${tag} is not published and no toolchain.yml run builds it; start toolchain.yml" >&2
          exit 1
        fi
        ;;
    esac
  fi
  if [ "$(date +%s)" -ge "${deadline}" ]; then
    echo "FATAL: ${repo}:${tag} is not published after ${wait_minutes} min; see the toolchain workflow's runs" >&2
    exit 1
  fi
  echo "Waiting for ${repo}:${tag}; toolchain.yml builds it ..." >&2
  sleep 60
done
