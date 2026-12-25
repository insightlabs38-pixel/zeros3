# 439: native journal keep size reservation tmpfs

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F22-I002 actual Linux keep-size preallocation of native journal fd1MiB, 256 1KiB operations and exact logical EOF84→27732B in all lanes, full native reopen/deep. tmpfs allocation28672→1052672B retained on reopen; total median16.66→21.73ms (three rotations). Not real durable-device evidence. No change to native flush/tail/recovery. Ext4 separate followup charges allocation and process write counters.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
