# Systematic scope coverage

Closed DF38 source, lines **72407–74642 inclusive**, 2,236 physical lines. Primary implementation scope ends with the full repZSReplayObserved body at 74568; include adjacent block and frame record ownership through UnitCount at 74642. Touched dependencies outside this section are the block decoder and reverse bit writer from the preceding section. Existing LR28 working points were reviewed for composition, not re-audited as new findings.

| DF38 declaration region | Ownership or check reviewed |
|---|---|
| 72407–72615 | Frame header canonical sizes; declared bounds and supported subset; no change. |
| 72616–72951 | FSE distribution, state spread, rank order, inverse allocation and publication; preserve predecessor semantics. |
| 72953–73169 | Huffman weight/tree and stream handling; exact and library-independent plaintext proofs remain. |
| 73172–73423 | Match model bounds, chain order, immediate proof, error handling and literal/match separation; no new model format. |
| 73425–73874 | Limits and output ownership; parser sequence storage, exact proof buffer, coding-table instance life and sink handoff. |
| 73876–74130 | Canonical checkpoint state, absolute offsets, warm-up ownership, range/plain reads and counters. |
| 74133–74384 | Exact varints, headers, FSE stream emission, reconstruction and error/sentinel propagation. |
| 74386–74642 | Replay output consumption, observer and checksum policy, copied skeleton descriptions. |
