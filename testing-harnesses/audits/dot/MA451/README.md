# MA451: pre-size the native bitwriter, not its separate output sink

MA446's outer-sink reservation hardly moved end-to-end allocation. MA448's final-copy shortcut helped in isolation but had smaller served benefits and added callback overhead. Reserve the **inner** bitwriter's staging slice using the verified bounded frame width, with at most one normal 32 KiB flush buffered upfront. The raw-frame path, stream bits, validations, hash checks and accounting are unchanged. The combined patch also takes the final slice when the writer never flushed; it is an ablation, not a prerequisite.

Two reversed process orders compare stock, inner-only, and combined using LR234's actual served oracle plus MA447's isolated native replay. All six runs of each test passed (27,648 served and 5,280 direct byte-checked queries). Examples, bytes allocated per 4 KiB request:

| Served case | Stock | Inner only | Both |
|---|---:|---:|---:|
| Lua warm, 32 KiB basis | 817,586 | 698,416 | 688,574 |
| Lua process-cache-cold, CDC | 1,280,486 | 1,149,612 | 1,149,822 |
| nginx warm, 32 KiB basis | 793,024 | 659,709 | 618,207 |
| nginx warm, 8 KiB basis | 650,300 | 518,058 | 476,528 |

Inner-only reduced served allocations by 10–16% on Lua and 7–20% on nginx. In-memory 4 KiB replay fell ~43% and ~57%, respectively. Native Lua median timings moved around parity. Inner-only nginx median improved in both orderings in each cell; e.g., warm 32 KiB was −4.7% and −11.1%. Combining both sometimes saves more bytes but does not preserve those latency gains, and carries a more complex ownership path. **Keep inner-only for focused qualification.** No CI, production default, or format change in this evidence; held-out zlib, race/static checks and the DF49 forward test are separate.

Reproduce with LR234 and MA447 test sources, original LR222 inputs and the exact MA443 overlay. Apply each diff independently, compile, then run the LR234 served-range test and MA447 replay diagnostic in reversed process order.
