# DF82/83 pack finalization and verification
Independent patches for 0796cc9ed88035b0f0ab2eb330faddd6a65dd936 and engine 649a7525f33c60466fbab33a24e5dac106814c97. Pick the scope you need; effects are not additive. None changes the pack format, digest requirements, or publication order.

| Patch | Evidence | Bounds |
|---|---|---|
| [MA2310 single segment seal tail](https://github.com/insightlabs38-pixel/zeros3/tree/0c027fa296f9ca24d70181cb160e7f7ac5ba8064/testing-harnesses/audits/dot/ma2310) | Large seal allocation 3.39→2.33 MB in both pack formats; exact file hashes, restart/concurrency/race and both Linux builds. | Segment sealing, not steady foreground PUT. |
| [MA2312 reuse the validated index CRC](https://github.com/insightlabs38-pixel/zeros3/tree/ae733268e7d70aeb1310b9b20e9d3aedd0ec1904/testing-harnesses/audits/dot/ma2312) | Large metadata verification ~25–30% less CPU; full raw staged verification ~3–9% less in the probe. | Still proves canonical entries/duplicates, SHA identity, and exact reread header/footer. |
| [MA2313 bounded index emission](https://github.com/insightlabs38-pixel/zeros3/tree/57261843ed6d3d7652fcdfaf8d1b6aa405d4c023/testing-harnesses/audits/dot/ma2313) | Large Finish allocation 852,504→7,320 bytes; four golden SHA controls and V1/V2 race/build checks. | Uses 128 rows per buffer at 1,024 or more records. Same pack and flush order. Not a general CPU win. |
| [MA2314 verifier scratch growth](ma2314/README.md) | 21–52% less allocation in useful verified-pack lanes; exact callbacks and race/build checks. | Grow within the existing size cap using validated lengths; no consistent CPU gain claimed. |

Verify regenerated producer identity after applying any change, and regenerate once on the combined source rather than merging generated stamp hunks. The earlier three-change staging bundle remains separate (MA2302). No whole root suite or upstream publication was performed for these patches.
