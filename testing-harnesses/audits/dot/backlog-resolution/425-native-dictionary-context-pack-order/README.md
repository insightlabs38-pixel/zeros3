# 425: native dictionary context pack order

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F17-I008 actual 96 native dictionary-coded records from three authentic Go/CLDR/ELF contexts. SHA order versus context grouped physical packs same1,508,334B; native repair copies and exact 288 verified ranges per lane, same window policy. Group order window reads236→134 and bytes31.01→17.64MB; mixed221→210 and29.03→27.53MB; sequential228→150 and29.90→19.68MB. Wall group mixed/slower despite fewer windows, sequential lower; local cache/context locality not enough for automatic format policy. No production change; real independent order/mixed holdout and whole/repair comparison needed.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
