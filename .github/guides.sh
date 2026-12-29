#!/bin/sh
# Lists every branch of the national guides whose latest commit is not in packs/ng/seen.txt.
# With GH_REPO set it opens one issue for each. Without it, it only prints them.
set -eu
seen=packs/ng/seen.txt
repos=$(sed -n 's/^\([A-Za-z0-9_.-]*\/[A-Za-z0-9_.-]*\) .*/\1/p' "$seen" | sort -u)
test -n "$repos"
for repo in $repos; do
  # A branch name is someone else's text, so only plain ones are read. A failed call stops the run.
  branches=$(gh api --paginate "repos/$repo/branches" --jq '.[] | select(.name | test("^[A-Za-z0-9._/-]{1,100}$")) | .name + " " + .commit.sha')
  test -n "$branches"
  printf '%s\n' "$branches" | while read -r branch commit; do
    if grep -qxF "$repo $branch $commit" "$seen"; then continue; fi
    title="$repo changed: $branch at $(printf %.7s "$commit")"
    echo "$title"
    test -n "${GH_REPO:-}" || continue
    test -z "$(gh issue list --state all --search "\"$title\" in:title" --json number --jq '.[].number')" || continue
    gh issue create --title "$title" --body "Read what changed: https://github.com/$repo/commits/$commit

If it is a new edition, compare the packages with \`harmattan guides\`, rebuild with \`packs/ng/core.py\`, and list every changed answer in the changelog. Then put the new commit in \`packs/ng/seen.txt\`."
  done
done
