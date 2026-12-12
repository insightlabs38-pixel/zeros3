# DF82/83 verified remote-read work

Read-only baseline `0796cc9ed88035b0f0ab2eb330faddd6a65dd936`, engine `649a7525f33c60466fbab33a24e5dac106814c97`. Audit-branch artifacts, not deployed defaults. The test endpoint is loopback. See LR719 for the research rationale.

| Area | Evidence and decision |
| --- | --- |
| Fixed verified-slice cache | MA2317/18: clean original A/B at equal budget. MA2320/21/22: 256 KiB has a measurable 2 MiB whole-cache capacity cost; a smaller reserve helps some mixes but still blocks 123 KiB entries. Do not make the original carve-out a blanket default. |
| Borrowed verified slices | MA2325 and MA2327 preserve incumbent whole-cache capacity; same-shard reclaim and epoch fencing passed race. Mixed traffic saved 8–11% backend bytes in steady tests and 6–8% over phase changes; whole-read return waves can fetch more because narrower preceding reads did not promote whole chunks. MA2326: two places bring little mixed benefit, leave out. |
| Compact sidecar directory | MA2328: dense offset vector used 52–57% less parser allocation and 16–22% less lookup CPU on eight genuine sidecars. MA2330 exact signed replay had unchanged remote bytes; whole-request speed was mixed. Keep scoped as metadata. |
| Not selected | MA2319 pointer-slice reuse gave under 1% alloc-count improvement. Fixed slice accounting diagnostics MA2324 remain an optional patch for the fixed layout, not evidence for borrowing. |

## Staged, not yet qualified

- MA2331 compares exact equivalent MRU/LRU bookkeeping on real verified sidecars under different numbers of resident keys. It is an experiment, not a new eviction policy.
- MA2332 is a clean compact-directory candidate: one backing allocation for dense heads and data starts, unchanged byte/digest contracts and existing cache-limit semantics. Use the test generator and wait for focus, race and both build receipts before taking its patch.
- MA2333 isolates stack scratch for the remote block-table parse. Do not infer a whole-read win from the parser micro alone.
- MA2334 strips test toggles from single-choice borrowing and checks the clean candidate's budget, expiry, purge, retirement, same-shard priority, signed readback and producer identity.

Restore from the pinned root source and the individual published harness folders. `ma2328/fetch-fixtures.sh` pins the two public tarballs. Stop any duplicate run if the exact phase receipt already exists; these staged scripts do not count as completed validation. New evidence replaces the pertinent line above.

## Verified and staged follow-ons

- [MA2332](ma2332/README.md): clean dense-sidecar patch, focused and race checks plus both Linux builds. [MA2335](ma2335/README.md) shows that tightening the sidecar budget at an equal byte number can force all requests in a just-fitting loop to reparse, so it is intentionally excluded.
- [MA2334](ma2334/README.md): clean single-choice verified span borrowing patch, focused signed lifecycle, race and both Linux builds. Exact clean replay MA2337 is staged.
- [MA2331](ma2331/README.md): intrusive LRU kept the exact order and removed a linear search/copy on cached directory access. Do not interpret the hot microbenchmark as whole-object throughput; MA2339 runs signed requests with zero versus 2,048 preloaded authentic sidecar aliases. MA2340 prepares the exact clean order-only patch.
- [MA2336](ma2336/README.md): remote block-table scratch corrected control, 3→1 parser allocations on eligible tables but no durable serving speedup; not selected. MA2338 examines separately whether offload writers can read table and dictionary bytes directly into the sidecar output arena rather than allocate/copy a temporary for each.
- [Recovery](run-tools/REMOTE-RECOVERY.md) was tested into a fresh temporary root with 350 source blobs and 43 audit files. It does not rerun tests or change Git refs.
