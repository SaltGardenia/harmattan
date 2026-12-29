# 0002: Testing running systems, and live checking

**Status:** accepted, 28 Dec 2026. Evidence: [running systems](../research/running-systems.md).

## Decisions
1. **Test real behaviour, not only files.** `harmattan test` writes, reads back and compares. A refusal counts only after the system has kept an ordinary child, and only for a status that means "this record is wrong".
2. **A person must say it is a test system.** Harmattan can't tell. It removes what it wrote, and names anything it couldn't.
3. **Live checking is a separate command, off by default.** It keeps nothing, needs a key, and refuses an unprotected network address unless told otherwise.
4. **It advises; it is not a gate that forwards records.** If it stood in the path, its failure could stop care.
5. **`not_checked` answers 200 with a header.** Refusing every kind of record we have no rules for would flood people. The header and body say it was not a pass.
6. **No alert sender of our own.** OpenHIM and Prometheus already reach people. We give them a clear status and counts.
7. **No Kubernetes files.** We found no evidence of its use in Nigerian health systems. Instant OpenHIE uses Docker Swarm. *Replaced by [0004](0004-deployment.md).*
8. **A second image with a shell.** GitLab and Jenkins run job commands in a shell inside the image. The main image stays empty.
9. **Bundles follow the national guide.** Nigeria's draft guide (0.9.0) describes a server that takes patients in transaction bundles and lists no single-patient create. So each situation goes in one transaction.
10. **Software that only sends is tested by a person or a script typing.** Harmattan can't press its buttons. It checks what arrives against what was asked for, including anything invented to fill a gap.
11. **"My software stopped me" is a person's word.** The report says so, and it counts only after an ordinary child has arrived.
12. **The receiver takes single records and PUT too, with a note.** Refusing them would stop the test before it found anything useful.

## Known conflict in the guide
The draft guide says Provenance is required for every operation, but its bundles make it optional. We follow the bundles.

## Licence
Apache 2.0. It allows commercial use, because the makers of health software are the main users.
