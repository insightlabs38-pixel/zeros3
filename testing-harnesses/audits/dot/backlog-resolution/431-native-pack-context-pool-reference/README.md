# 431: native pack context pool reference

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F17-I012 actual native cold-pack dictionary contexts for four historical Go releases and five Gateway revisions. Every record exact, native repair copy remains. Go native 2,363,488B, forced common 2,349,016B, hypothetical external-context lower bound2,271,424B (77592B exact repeat savings, before new format/repair metadata); native contexts already repeat 24784B. Gateway native777937B, forced1024679B, even hypothetical pooled955863B (+22.9%). Strong negative blanket common-context default, modest Go opportunity only. Preserve per-pack local repairs; external immutable context registry would require separate durability and eviction contract and demonstrated net gains.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
