# 437: native snapshot only retained root reference

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

F21-I004 actual same-store Go/ELF/DLL two real versions, snapshot old root protected while ordinary history pruned to zero. Native optimizer considers both roots but chooses reverse direction (old snapshot into current), never current into snapshot; native planned body bytes2.779→1.635MB Go,4.216→2.418MB ELF,.500→.393MB DLL. Total physical including metadata/cache grows vs no-opt snapshot controls (Go1.745→1.970MB, ELF2.564→2.728MB, DLL.537→.590MB). After snapshot delete/replan current exact, physical near no-snapshot baseline, old snapshot root fully verified while retained. No cross-tenant or new retained-base policy. Initial helper-only build failure preserved; native exact scope prefix respected.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
