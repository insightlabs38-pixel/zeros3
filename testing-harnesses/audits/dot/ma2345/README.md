# MA2345: measure whether copying raw blocked spans is worth touching

Survey restartable records in existing native cold packs before trying to let a verified raw block lend its owned payload to the span reader. Count legal 4 KiB start offsets internal to one raw block and to a consecutive raw run within each validated record. This is a representation-eligibility census, not an access trace, traffic or a latency result. Entirely raw records already take another path.

| Fixture | Raw blocks in restartable records | 4 KiB starts wholly inside one raw block |
| --- | ---: | ---: |
| nginx release slices | 0 / 172 | 0 / 8,175,700 |
| zstd release slices | 2 / 170 | 20,673 / 7,698,838 (0.27%) |
| Seeded striped synthetic control | 10 / 154 | 118,964 / 5,886,666 (2.02%) |

No longer consecutive raw run widened the eligible starts. The potential optimization would need an independently verified population where raw blocks are common *inside* restartable records, not just incompressible whole raw records. Do not add a branch to this serving path for these fixtures. Reproduce against the pinned base and archived fixture hashes via `bash ma2345/run.sh`. Full compact census in `raw/native.log`.
