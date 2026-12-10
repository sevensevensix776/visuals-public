---
title: Query blocks
sources: cwlogs
---

# Query blocks

:::query mcp-requests source=cwlogs
SELECT substr(timestamp,6,5) AS Day, count(*) AS "MCP requests"
FROM logs
WHERE service='api' AND timestamp >= date(:today,'-2 days')
GROUP BY Day ORDER BY Day
:::

:::chart bar query=mcp-requests title="MCP requests per day" unit=requests
:::

:::query top-tools source=cwlogs
SELECT tool AS Tool, count(*) AS Calls FROM tools GROUP BY tool ORDER BY Calls DESC LIMIT 3
:::

:::table query=top-tools title="Top tools" nofilter
:::

:::query not-run source=cwlogs
SELECT 1 AS n
:::

:::chart line query=not-run title="A query that has not run yet"
:::
