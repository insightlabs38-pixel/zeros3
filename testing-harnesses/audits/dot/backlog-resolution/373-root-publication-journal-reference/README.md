# 373: Native volume/tree root publication append journal
Strong held independent DF150 architecture reference, exact owner DF151 source 41fabe8c60e7769a411d3dde0321347790e42840. Actual 128 edits each on native volume and file tree populated with authentic ELF slices; 258 exact committed native generation root files, 192 actual native generation deletions, 66 native live roots. Native store deep verification passes. Reference appends framed exact native root bytes and typed tombstones, monotonically sequenced SHA chain, outer exact length and receipt. Replay parses actual native root formats and verifies receipt and operation identity. Every cut byte within six representative records returns exactly the preceding valid prefix; complete changed receipt refuses. Restored live map equals actual native root files. No power-cut or production root-format claim.

Actual root-only publication I/O, with setup directories already durable and chunks already published. Native-style file fsync/rename/directory sync against append plus one fsync per event; 450 actual events, including deletions, one local run per filesystem.

| Filesystem | Root files total | Append total | Median root-put file → append | Physical live file representation → entire append history |
|---|---:|---:|---:|---:|
| ext4 (0xef53) |1.178s|0.588s|1.864ms →1.043ms|303,104 →126,976B|
| tmpfs |5.20ms|0.199ms|10.95µs →0.30µs|270,336 →122,880B|

Append contains all 450 events (121,062 logical bytes), including deleted roots, rather than just live set; original root payloads sum77,514 bytes. Exact root-only physical and time effect is promising; does not include native block/map commit time. Production needs root namespace index and atomic compatibility migration, reader and maintenance capture, append durability/error semantics, bounded replay and compaction/checkpoints, exact root identity conflicts, retention/import/recreate, restart and actual filesystem fault qualification. Do not replace current publication merely from this experiment.
