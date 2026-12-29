# 0006: A readiness report, not a score

**Status:** accepted, 29 Dec 2026.

## Decisions
1. **Requirements are data, with a source and a page.** `packs/ng/requirements.json` lists them in our own words. A test fails when one points to a rule, test or profile that does not exist. When Nigeria publishes its own test cases, the file changes and the program does not.
2. **It reads reports people already have.** There is no second checker. The same rules give the same answer in both places.
3. **Four results and no score.** One number would hide what nobody tested. "Not tested" and "yours to prove" are always counted in the first lines.
4. **A failure always wins, and doubt is never a pass.** One unfinished record keeps a requirement at "not tested".
5. **Old and new rules never mix.** Each report carries the ID of its rules, and one made with other rules is refused.
6. **It never repeats a report.** It reads kinds, codes and results. Titles come from our own rules.
7. **Dates name who gave them.** A start date that only others have reported says so.
8. **New problems can be told from old ones.** `check --known` matches record, rule and answer. A flag that turns into a refusal is new, and an unfinished check is never known.

## Left out
A badge, AI that reads the law and decides, consent management, security scanning, a hosted dashboard, and other countries until someone there will own the rules.

## Evidence
[Nigeria Digital Health Architecture](https://www.digitalhealth.gov.ng/relevant-documents), pages 19 to 22, 33 and 46. [Kenya's certification regulations](https://new.kenyalaw.org/akn/ke/act/ln/2025/76/eng@2025-04-11). [Inferno's numbered requirements](https://inferno-framework.github.io/docs/advanced-test-features/requirements.html).
