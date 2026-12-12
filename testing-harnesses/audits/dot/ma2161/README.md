# MA2161: Use original typed component identities in incumbent planning

Measure building the actual incumbent `keepOpt` from published curl pin and representation records. Compare binary piece iteration, independent one-shot physical pricing (instead of a new empty memo per first-seen component), and both. Controls cover current physical pricing and recompression pricing with fresh and filled component-ID graphs.

All 448 measurement rows preserve the complete `rgOpt`, component order/IDs, logical and physical lengths and raw flags. These are native graph calls, not simulated serialization or full optimizer time. CSV is losslessly extracted from the relevant raw measurement lines; source log SHA and successful test outcome are recorded.

- Typed pieces alone cut allocation **42%** with 64 pieces on filled graphs, and **34%** with 4,096, seven of seven pairs under both pricing rules. Fresh graphs retain more real pricing work and improve about 12–24% allocation in those lanes. CPU on filled 64/4,096-piece graphs is 0.623–0.680×.
- Bypassing the per-lookup memo has no repeatable allocation change. CPU wins vary, so keep it separate rather than relying on a favorable cell.
- Native representation metadata stays on the old path; costs are exact and memory is effectively unchanged.
- A real whole-plan holdout is the next gate. Do not infer total optimizer savings from this measured subsection.
