---
title: Filters
sources: cwlogs
---

# Filters

:::query usage source=cwlogs
SELECT day AS Day, person AS Person, area AS Area, kind AS Kind, count(*) AS Calls FROM grain GROUP BY 1,2,3,4
:::

:::filters
Day | Date range | days 1,3,7 default=3
Person | Person | select
Kind | Reads or writes | select
:::

:::metrics query=usage compare=prior spark
Calls | sum:Calls
People | distinct:Person
Writes | sum:Calls@Kind=write | down_is_good
Top area | top:Area:Calls
:::

:::table query=usage filtered by=Person agg="Calls=sum:Calls,Share=share:Calls" sort=Calls title="Calls by person"
:::

:::chart bar query=usage filtered by=Day agg="Calls=sum:Calls" title="Calls per day"
:::

:::chart bar query=usage filtered orient=row by=Kind agg="Calls=sum:Calls" title="Calls by kind"
:::

:::chart bar query=usage filtered by=Nope agg="Calls=sum:Calls" title="Bad column"
:::
