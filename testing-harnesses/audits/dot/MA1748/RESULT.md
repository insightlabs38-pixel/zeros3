# MA1748: only promote a repeated range if the whole chunk can fit

DF79 engine baseline `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`, commit `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`. Apply the engine patch with `patch --fuzz=0 -p1`; adjacent Go test supplies edge and native behavioral coverage.

The existing validation and cache-hit path remain unchanged. On a repeated miss, the existing partial reader avoids trying to warm the decoded cache only when the whole chunk plus its existing 128 B charge cannot fit in any shard. The insertion path also avoids copying data that insertion must reject. The immutable shard capacity and exact-fit case are tested; healthy local blocked/remote LZRC reads, producer identity, five focused/four race checks and both Linux builds passed.

[MA1741](../MA1741/), [LR578](../LR578/) and [LR581](../LR581/) on source, compiler tar and ELF fixtures found 62–71% fewer returned pack-file bytes on repeated 4 KiB reads at 1 MiB decoded cache. Wider 48 KiB holdouts returned 39–52% fewer file bytes. File call counts increased; roomy cache controls matched their old behavior. In the local remote-backend simulator [LR579](../LR579/), first repeat dropped 3 GETs and 65,536 B at 1 MiB with normal remote-page caching, no extra backend GETs in the sampled cold or warm bursts. Do not interpret file calls as physical device operations or local simulator timings as cloud promises.

No format change, persisted proof, cache size change or relaxation of checks. The partial path is the stock path and remains limited to its existing supported records.
