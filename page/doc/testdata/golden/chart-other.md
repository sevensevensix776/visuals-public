# Top N and Other

:::chart line title="Requests by client, six clients" unit=requests
Day,Claude,Claude Code,cerebro-hud,web,mobile,curl
Mon,40,30,20,10,5,1
Tue,44,28,22,12,4,2
Wed,41,35,19,9,6,1
:::

:::chart bar x=Day series=Client y=Requests top=2 title="Long rows, top 2 plus Other"
Day,Client,Requests
Mon,Claude,40
Mon,web,10
Mon,curl,1
Tue,Claude,44
Tue,web,12
Tue,mobile,4
:::
