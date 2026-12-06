# LR69 active: lifetime-aware native CLR decoder directories

Start from MA117 selected SHA-256 4216385e645a78692304b98801ee91cbd453b499a8e1f9db1211a6d097176200. Closed upstream DF42; active DF43 at 25615d3f58d is not a baseline. MA117 repaired encoder lifetimes; LR68 studied compact representations and found a transient allocation trade. This batch changes neither representation nor wire: it studies when decoders still need each directory.

- Read recent primary work on liveness, peak-memory scheduling, exact reuse and cost-aware cache placement. Contrast ownership and next use with actual physical arrays; treat future-known optima as lower bounds, not knobs.
- Capture original native decoder calls, reference stages, reused aliases and real allocated directory geometries from independent release DLLs. Verify each restored source and captured order. Never break the decoder's preparatory ready-state, exact stream remainder, error contract or existing command limits to enforce a memory target.
- Compare current retention, sound end-of-stage release, conservative table/key reasoning, future-known last-use oracle, bounded eviction with measured rebuild price. Include actual build allocations/elapsed and a physical peak check, not only idealized array charge. Keep CLR, DEX and previously frozen native wire qualification coherent.
- Preserve a prototype and useful negatives even when safe baselines dominate. Prefer default integration only with a measurable resident gain, unchanged wire and error behavior and bounded rebuild work. Publication is only to audit/dot.
