# 438: native watermark group accounting tmpfs

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F22-I016 native actual 96 1KiB operations per arm, steady/idle burst and1/8 clients, lazy/sync modes three rotations. Exact native slot generation deltas and journal coverage, full/deep/reopen. Single writer96 slot updates49,152B payload; 8 writers steady median46/37 groups and23,552/18,944B lazy/sync; idle burst54/40 groups, 27,648/20,480B. /proc/self/io write_bytes zero on tmpfs; not physical disk-write measurement. Sync idle 8-client p50 .324→1.133ms; timing variable. Held unchanged, ext4 follow-up needed.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
