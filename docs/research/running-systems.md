# Running systems

What we found about testing, watching and alerting on health systems, on 28 December 2026. It supports [decision 0002](../adr/0002-running-systems.md) and [decision 0004](../adr/0004-deployment.md).

"Read" means we read the source itself. "Summary" means we saw only a search summary or a report about it.

| Finding | Source | Confidence |
|---|---|---|
| Inferno documents use in pipelines. Its template runs scripts on pull requests against a fresh test instance | [Inferno docs](https://inferno-framework.github.io/docs/ci-cd-usage.html), read | High |
| An outside health project runs an Inferno kit on every push to main and on related pull requests, against its own server started in the pipeline | [emuhealth workflow](https://github.com/emuhealth/emuhealth/blob/main/.github/workflows/inferno.yml), read | High, one example |
| Inferno's public sites say not to use patient data. The local case was asked in 2022 with no archived answer | [Inferno](https://inferno.healthit.gov/about), [chat](https://chat-archive.fhir.org/stream/179309-inferno/topic/Using.20local.20Inferno.20to.20test.20production.20FHIR.20api.20with.20PHI.html), read | High |
| Watching live US systems is a separate tool, Lantern. It checks public endpoint details, not patient records | [ONC](https://healthit.gov/interoperability/investments/lantern-project/), summary | Medium |
| US HTI-5 final rule drops yearly real world testing plans but keeps the duty to test | [Healthcare Dive](https://www.healthcaredive.com/news/onc-cuts-health-it-certification-criteria-in-hti-5-final-rule/872876/), part read, and law firm summaries | Medium |
| HAPI FHIR can check records as they are saved, and either refuse them or save them with a tag | [HAPI docs](https://hapifhir.io/hapi-fhir/docs/validation/repository_validating_interceptor.html), read | High |
| US vaccine registries check live messages. Washington refuses errors, accepts warnings, and sends a report to a named contact | [Washington DOH](https://content.govdelivery.com/accounts/WADOH/bulletins/3f2c1ac), read | High |
| Indiana's version of that report is typically weekly, by email | Indiana guide, summary | Medium |
| OpenHIM already sends email or SMS alerts by HTTP status and failure rate, plus daily and weekly reports | [OpenHIM 5.2.5 docs](https://cdn.jsdelivr.net/npm/openhim-core@5.2.5/docs/user-guide/alerting.md), read | High |
| Nigeria's EMR to National Data Repository link uses OpenHIM | PHIS3 project page, summary only: its certificate has expired, and it is undated | Medium |
| Nigeria: EMRs supported in over 4,500 facilities; a layer linking EMRs to DHIS2 is developed; the share of EMRs actually linked is "data not available" | [Joint Annual Review 2026](https://nigeriahealthwatch.com/wp-content/uploads/2026/11/JAR-2026.pdf), read | High |
| No Nigerian conformance or certification programme found | Search only | Low: not finding one is not proof |
| Pipelines at work: GitHub Actions 47%, GitLab 32%, Jenkins 28% | [JetBrains 2026](https://blog.jetbrains.com/teamcity/2026/10/state-of-cicd-2026-report/), read. Global, not Nigerian | Medium |
| GitHub shows SARIF free on public projects. Private ones need paid Code Security | [GitHub](https://docs.github.com/en/get-started/learning-about-github/about-github-advanced-security), read | High |
| GitHub `::error file=,line=` messages mark lines from any workflow. No paid-plan limit found on that page | [GitHub](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands), read | Medium |
| GitLab reads JUnit XML | [GitLab](https://docs.gitlab.com/ci/testing/unit_test_reports/), read | High |
| Good alerting: few alerts, on symptoms, none where nothing can be done | [Prometheus](https://prometheus.io/docs/practices/alerting/), read | High |

## Checked by running it
- **HAPI FHIR 9.0.0, default settings:** 13 of 23 situations handled. It kept all 12 unusual but real cases unchanged, and 10 of 11 wrong records too.
- **OpenHIM 8.5.0:** a reject from Harmattan as the primary route sent an email. The same reject on a second route sent none.
- **Live checking,** on 2 processor cores with one patient and one dose in each message: about 660 messages a second with 8 senders, half under 9 ms and 99% under 72 ms, using 294 MB of memory. This was one 15-second run.

## Where systems run
- Instant OpenHIE v2 supports Docker Swarm only ([documentation](https://jembi.gitbook.io/instant-v2/getting-started/quick-start), summary). Jembi's platform includes Prometheus and Grafana ([code](https://github.com/jembi/platform/tree/main/monitoring), read).
- LAMISPlus, a Nigerian HIV record system, runs as a Java file with PostgreSQL ([code](https://github.com/lamisplus/Core), summary).
- We found no source for which operating systems Nigerian facilities use, or which cloud Nigerian health developers prefer.

## What it led to
Checking files cannot show whether software accepts an unnamed baby. That is why `harmattan test`, `simulate`, `practice` and `receive` work with running software.
