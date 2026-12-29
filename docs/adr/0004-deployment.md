# 0004: Installing and deploying

**Status:** accepted, 28 Dec 2026. Replaces decision 7 of [0002](0002-running-systems.md).

## Decisions
1. **A plain Linux server and an offline install come first.** Nigerian health systems often run on a server in the building, with an unreliable connection.
2. **One image and one program for every place.** Compose, Kubernetes, Render and Cloud Run files only say how to start it. They hold no logic of their own.
3. **Kubernetes files are now included.** We still found no evidence of its use in Nigerian health systems. The project should fit teams that do run it, and one short file covers them.
4. **Sign-in from the first minute.** No file we ship starts an open page.
5. **The server script can undo itself.** It backs up before an update, tries the new version, and puts the old one back if it doesn't answer. It backs up every night too.
6. **Files name an exact version, never `latest`.** An answer must not change on a day nobody chose.

## Limit
Render, Cloud Run and Kubernetes files were checked for form, not run on those services.
