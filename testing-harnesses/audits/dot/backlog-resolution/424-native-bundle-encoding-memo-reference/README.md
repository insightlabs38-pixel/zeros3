# 424: native bundle encoding memo reference

Exact owner DF151 source blob 41fabe8c60e7769a411d3dde0321347790e42840.

Successive native snapshot bundles of genuine chronological Go and ELF versions, test-only 2/16MiB deterministic encoding memo. Native full chunk verification and independent digest before memo hit, byte-identical bundles with ordinary native import/deep. Go 16MiB 92 hits/151 misses across four snapshots, retained4.91MB; snapshot2 48–54→25–29ms; first snapshot usually increases allocation ~2MB, last mixed. ELF zero hits across 295 misses, retained up to11.69MB, allocation premium; wall mixed and host noise. No blanket memo or production format change; real overlap admission and lifecycle must justify resident memory.

Reproduce using exact owner engine, Go1.27, GOMAXPROCS=2 and ZEROS3_BACKLOG_251_ROOT fixture root.
