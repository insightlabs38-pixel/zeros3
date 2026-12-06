# MA130 complete: reuse the buffer used to verify retries
Selected the retry-only patch. Replays still compare every byte already handed to a reader, never overwrite published page buffers, and verify lengths and response geometry as before. Scratch is independent of destination pages, reused across comparisons and attempts in a single GET. It grows only when a replayed page exceeds its current capacity. A successful first attempt allocates no scratch.

| Controlled read | Baseline allocated B/op | Retry-only allocated B/op |
|---|---:|---:|
| Single cold page | 22,532 | 22,532 |
| 8 cold pages | 139,041 | 139,041 |
| 32 cold pages | 538,837 | 538,839 |
| 128 cold pages | 2,137,535 | 2,137,550 |
| 32 warm pages | 256 | 256 |
| 32 pages with late retry | 1,057,205 | 562,936 |

On six paired rounds the late 32-page retry used 46.8% fewer allocated bytes and 342 to 310 allocations. Local elapsed time includes intentional jittered retry backoff; do not generalize it as a network speedup. The 128-page prefix sweep separately measures early through late interruptions, showing whether savings grow with the number of pages already published. See raw/replay-span.tsv.

The pointer-view and inline destination-vector controls saved at most about 1.2 KB per ordinary cold operation in this panel, with inconsistent timing. The single-byte tail probe also did not consistently improve cold-read time. Combining all changes increased paired time on single-, eight- and 128-page cold reads despite small allocation wins. The combined code remains in patches/combined-candidate.patch; it is not selected.

Focused native tests passed on the retry-only source, including raw, blocked and native offloaded reads, offload/recall/collect, disk handles and MA128 verification. The standalone race tests passed for 16 iterations of streaming first-page arrival, transfer retry, and disjoint page ownership. The combined candidate additionally restored all 360 LR80 corpus ranges on the stock planner. Build and vet passed. Full root suite and real WAN were not exercised.
