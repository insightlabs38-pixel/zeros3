# MA2366: sparse metadata planner in a populated store

Follow-up to isolated MA2359. Install the same real data/inline metadata workload into a store alongside 65,536 old still-indexed digests, once with resident index and once with verified locator runs. Test binary full usage (the selected MA2357 path) against targeted exact lookup; preserve ordered bundle choices, a real metadata-blocked pack, and budget/counter semantics. Apply the candidate with signed readback and compare live bodies. This is a pre-GC inventory fixture, not a production scale claim. Qualification pending.
