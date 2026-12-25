# 427: native plan cache obsolete content census

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F20-I014 native exact plan-key observation on four chronological Go keys, two pruned/deleted; actual cache27 entries857899B logical,888832B allocated, 18 mapped,14 obsolete mapped,430825B of obsolete standalone files; prospective reverse map1618B uncompressed. Exact mapped purge of disposable cache clone leaves413036 logical/425984 allocated. Strong possible cache footprint win for this retained-history case; nine unmapped entries untouched, no deleting live cache or production reverse-index lifecycle. Native authoritative mutation remains independent.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
