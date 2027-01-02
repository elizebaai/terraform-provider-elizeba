#!/usr/bin/env bash
# Run only from the default branch. Never check out a triggering run's source.
set -euo pipefail

[[ $GITHUB_REF == refs/heads/main && $GITHUB_REF_PROTECTED == true ]]
[[ $RELEASE_ACTOR_ID =~ ^[1-9][0-9]*$ && $PUSH_ACTOR_ID == "$RELEASE_ACTOR_ID" ]]
[[ $RELEASE_TAG =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]
[[ $TESTED_SHA == "$GITHUB_SHA" && $(git rev-parse HEAD) == "$GITHUB_SHA" ]]
[[ $(git rev-parse --verify "refs/tags/$RELEASE_TAG^{commit}") == "$GITHUB_SHA" ]]
# A branch with a version-like name cannot stand in for the tag.
if git show-ref --verify --quiet "refs/remotes/origin/$RELEASE_TAG"; then
  exit 1
fi
