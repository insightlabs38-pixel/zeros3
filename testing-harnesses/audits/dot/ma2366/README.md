# MA2366: sparse metadata planner in a populated store

Follow-up to isolated MA2359. Install the same real data/inline metadata workload into a store alongside 65,536 old still-indexed digests, once with resident index and once with verified locator runs. Test binary full usage (the selected MA2357 path) against targeted exact lookup; preserve ordered bundle choices, a real metadata-blocked pack, and budget/counter semantics. Apply the candidate with signed readback and compare live bodies. This is a pre-GC inventory fixture, not a production scale claim. Qualification pending.

## Result

Both real fixture stores had 64 existing hot packs, 25 recently moved cold packs, 88 live manifests and a genuine retained inline pack. The persisted store had eight locator runs. Exact reports, ordered groups and retained-metadata counts matched in each arm, and the targeted plan applied with signed upload/readback and exact surviving bodies.

Relative to binary full usage, the targeted-path dry-run CPU was .186× resident and .062× persisted; allocated bytes .955× and .142× respectively. These are seven interleaved paired medians over four dry runs per arm, not applied-throughput ratios. The synthetic historical inventory is deliberately sparse before GC; dense manifests remain on the sequential fallback because MA2359 showed point lookups could double allocation bytes there. MA2368 qualifies a conservative 128-manifest cutoff, which bounds this exposure rather than fitting a threshold to the best ratio.
