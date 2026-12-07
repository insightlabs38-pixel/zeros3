# MA501: retain the memory patch, do not select the stack
The forward stack MA493 + MA497 is byte-exact in 4,392 physical size-sweep reads plus 15,360 wider-offset controls, with identical native recipe and object identities. Regenerated guard and focused verification passed. Scope: one runtime CPU, two mirrored processes each, ordinary GC plus separate fixed no-GC groups.

* 4 KiB native reads: narrow plain 450,597 → 192,556 B (−57.3% both processes); 561-column plain 914,582 → 656,555 B (−28.2%); 128-column Zstd mid-body −4.1%. Allocation remains flat for ≥256 KiB and whole output.
* CPU at 4 KiB was favorable in narrow plain (−31.9%, −5.7%) and wide plain (−17.4%, −2.9%). The 128-column Zstd mid-body case rose +49.1%, +31.9%, **opposite** to the dispersed 4 KiB workload (−32.2%, −11.2% ordinary). That is not enough to claim a general regression or improvement.
* 561-column whole case rose +12.3%, +11.6% on these controls even with essentially the same allocation bytes. Several large partial cases also rose. Retain MA497/501 as measured alternatives; do not promote the shared-writer body. [MA505](../MA505/PLAN.md) does not change the ordinary writer and limits scope to short partial reads.

[Matched sizes](raw/sizes.tsv), [offset panel](raw/cpu.tsv), [raw logs](raw). Standalone MA497 qualifications are separate from this particular stacked run.
