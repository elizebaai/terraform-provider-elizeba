#!/usr/bin/env bash
set -euo pipefail
script="$(cd "$(dirname "$0")" && pwd)/release-ref.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"
git init -q -b main
git -c user.name=test -c user.email=test@example.invalid commit -qm fixture --allow-empty
export RELEASE_ACTOR_ID=123 PUSH_ACTOR_ID=123
export GITHUB_REF=refs/heads/main GITHUB_REF_PROTECTED=true RELEASE_TAG=v1.0.0
GITHUB_SHA=$(git rev-parse HEAD)
export GITHUB_SHA TESTED_SHA="$GITHUB_SHA"
git tag "$RELEASE_TAG"
bash "$script"
reject() {
  if env "$@" bash "$script" 2>/dev/null; then
    echo "Unexpected release eligibility" >&2
    exit 1
  fi
}
reject PUSH_ACTOR_ID=456
reject RELEASE_ACTOR_ID=
reject RELEASE_ACTOR_ID=invalid PUSH_ACTOR_ID=invalid
reject GITHUB_REF_PROTECTED=false
reject GITHUB_REF=refs/tags/v1.0.0
reject RELEASE_TAG=v1.0.0-rc
reject RELEASE_TAG=v1.0.1
reject TESTED_SHA=unreviewed
git update-ref refs/remotes/origin/v1.0.0 HEAD
reject
git update-ref -d refs/remotes/origin/v1.0.0
git -c user.name=test -c user.email=test@example.invalid commit -qm newer --allow-empty
reject GITHUB_SHA="$(git rev-parse HEAD)" TESTED_SHA="$(git rev-parse HEAD)"
