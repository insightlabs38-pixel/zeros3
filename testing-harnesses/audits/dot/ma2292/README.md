# MA2292: whole offline repack control for lazy DEFLATE writers
Go 1.27 amd64 on verified DF82/83 `0796cc9e` / engine `649a7525`. Each run begins from an identical copy of an independently built, sealed store. Execute the real exclusive offline repack, including open, reachability, staging, verification, publication, retirement, and close. Reopen afterwards and check sampled live objects; those reads are outside timing. Each lane had six rotated three-arm repetitions, for 54 actual repacks and 3,276 reopened exact-byte object reads. All pack-file SHA lists, codec counts and output sizes matched across arms.

| Store | Candidate allocated bytes/stock1 & 2 | Process CPU/stock1 & 2 | Wall/stock1 & 2 |
|---|---:|---:|---:|
| 1,280 small JSON objects | .901 / .901 | .889 / .947 | .894 / .964 |
| same mix + 160 nginx 32 KiB windows | 1.000 / 1.000 | 1.019 / 1.012 | 1.033 / 1.010 |
| same mix + 160 curl 32 KiB windows | 1.006 / 1.000 | .964 / .946 | .969 / .967 |

The real JSON-only repack used 2,560 preset records and no independent DEFLATE, with three writer creations versus zero. Mixed stores contained 171–173 ordinary DEFLATE records and six identical output packs; they produced no repeatable allocation win. This validates a narrow small-preset allocation improvement, not a blanket speedup. No native LZRC in this test; see MA2287 for the cold scope. Run `bash ma2292/run.sh` from the audit harness root using MA2283's generator.
