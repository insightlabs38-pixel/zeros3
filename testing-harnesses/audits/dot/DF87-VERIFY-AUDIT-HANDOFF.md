# DF87 Verify audit handoff

Source pin: DF87 preview `16a1be9dc356c056ce4b763dae137259b213c9fa`, engine `d42ae0ca56927c81a366ded9c79a9429061e8f04`. The lane was not marked ready during this work. This audit does not modify its ref or imply integration against the final branch.

| Candidate | Evidence | Practical scope |
| --- | --- | --- |
| [Compact retained authority-job metadata](ma2442/README.md) | 4 focused + 2 race on earlier `ead4660` | Recheck on the final branch; isolated retained scheduler memory, not full RSS. |
| [Select only represented, referenced roots](ma2452/README.md) | 6 focused + 3 race and exact native throughput tests in MA2455/2457 | Larger ordinary-object Verify avoided roughly 3.5–4.5% allocated bytes; use case is many unrelated roots. |
| [Typed, stale-bounded heap](ma2461/df87-preview-typed-bounded-heap.patch) | [MA2462](ma2462/README.md) standalone focus/race; MA2461 exact A/A/B | Large shared planner 33.74→8.47 MB. Tiny versus full decode cost in existing end-to-end fixture. |
| [Contiguous group membership](ma2466/df87-preview-flatten-plan-groups.patch) | MA2463 extracted exact; MA2466 native report/transfer; MA2469 standalone | Disjoint planner strongly improved; shared plan phase roughly flat at broad scale, no full Verify timing claim. |

Prefer independent patches for selective reuse. MA2470 contains the two planner candidates together with six passing focused tests and three passing races; do not apply that patch on top of its components. MA2471 (no-repeat shortcut) and MA2472 (per-worker digest scratch) are optional independent candidates with their own receipt requirements. Do not add estimated improvements.

**Do not promote:** adjacent bundle dispatch (MA2458/2459: no full I/O gain), sparse read-result map/ring (MA2464: small method saving, no full gain), per-worker hash-state freelist (MA2468: savings on an artificial method, no robust full gain), or altered reuse heuristics (LR736/737: exact stock tie or ~0.2% max headroom in decoded bytes). Those experiments retain reproducible source and receipts.
