---
title: Outreach export, week check
date: 2026-11-18
---

# Outreach export, week check

:::tiles
1,204 | rows exported
12 | orgs flagged {hot}
3 | tickets open
:::

> [!ASK]
> **What happened**: The Friday export wrote 1,204 rows and flagged 12 orgs for review (see ENG-548).
> **Proposal**: Send the 12 flagged orgs to Sam, starting with @org:Acme.
> **Risk**: A wrong match could mail a founder twice; the send is idempotent per row.
> **Next**: Say "yes" and I queue the send.

> [!RISK]
> The export reads one mailbox only. Rows from any other inbox are [[never counted|Only Priya's inbox is read by Cerebro jobs; see `agent-docs` for the rule.]].

> [!DONE]
> Rows today: <!-- live: wc -l < /tmp/export.csv -->1,204<!-- /live · 2026-11-18 -->.

> [!NOTE]
> Plain Markdown readers see a quote with a bold label.

## Detail

:::more How the export runs
The job runs nightly and writes a CSV.

- Source: the `outreach` table.
- Owner: @org:"776 Foundation" asks for the file.
- Fix history: ENG-501 and ENG-512.
:::

:::more What a hover looks like
Point at the dotted words: the [[export job|Runs at 02:00 PT and writes one CSV per day.]] has context here.
:::
