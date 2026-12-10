---
title: Data blocks sample
owner: claude
status: active
updated: 2026-11-23
---

# Data blocks sample

Charts, sortable tables and sparkline tiles, from data files next to this doc.

:::tiles src=data/tiles.json
:::

:::tiles
12 | orgs flagged | spark=1,3,2,5,8 {hot}
3 | [[tickets open|ENG-1 to ENG-3]]
:::

## People per day

:::chart line src=data/days.json title="People per surface, last 7 days" unit=people
:::

## Calls per day

:::chart bar title="MCP calls per day" source="inline sample"
Day,MCP calls
Mon,120
Tue,180
Wed,160
Thu,240
Fri,210
Sat,60
Sun,236
:::

## Tools

:::table src=data/tools.json sort=Calls desc filter
:::

## Missing file

:::chart bar src=data/nope.json title="A data file that is not there"
:::
