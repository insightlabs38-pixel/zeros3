# MA2983 · Whole-maintenance deficit was not confined to listing

Actual captured run: four stock/prefix/A-A triples, 144 exact
signed ranges, native ext4 and matched outcomes. Every reclaim
arm removed 96 real detached loose files, 102,864 reported bytes.
The experimental predicate ran on every intended list call.

| Quiet phase | Prefix CPU | Exact A/A CPU |
|---|---:|---:|
| Entire pass | 1.134× | 1.000× |
| Listing | 1.066× | 1.008× |
| Loose-file pass | 1.126× | 1.008× |
| Graph mark | 1.131× | 0.997× |
| Chunk check | 1.112× | 1.040× |

Actual reclaim prefix CPU was 1.170×, listing 0.963× and graph
mark 1.257×; results varied by pair. Nested timers are not
additive. The earlier graph mark is not directly changed by this
patch, and attribution does not prove why it moved. Keep default
held. MA2984 changes the arm only when listing starts and
interleaves on one warmed store to separate current-treatment
cost from across-store scheduling/carry-over. No scan proofs
were removed.
