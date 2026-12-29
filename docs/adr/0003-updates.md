# 0003: Updates

**Status:** accepted, 28 Dec 2026.

## Decisions
1. **Only when asked.** Many tools look for updates in the background; GitHub's own command line does so once a day. Harmattan promises to send nothing, so only `harmattan update` looks.
2. **Check, try, then replace.** The download must match the published checksum and pass every built-in case on this machine. The old copy stays for `--back`.
3. **Never move to an older version by itself.** A stale or replayed release page can't undo a fix.
4. **Leave other owners alone.** Containers, package managers and source builds update their own way.
5. **Show rule changes.** An update can change answers, so it lists the rules that differ.
6. **A thin command over `internal/update`.** The checking core still never touches the network, clock or disk.

## Limit
The checksums come from the same place as the program. They catch damage, not a stolen release account. Releases also carry a signed record of where they were built, which `gh attestation verify` checks. The program doesn't check that itself, because the library would be larger than Harmattan's own code.

## Evidence
[The Update Framework](https://theupdateframework.io/security/), [uv's installer](https://docs.astral.sh/uv/getting-started/installation/), [GitHub CLI's update check](https://github.com/cli/cli/blob/trunk/internal/update/update.go), [GitLab's upgrade plan](https://docs.gitlab.com/update/plan_your_upgrade/), [OpenSSF baseline, August 2026](https://baseline.openssf.org/versions/2026-08-28).
