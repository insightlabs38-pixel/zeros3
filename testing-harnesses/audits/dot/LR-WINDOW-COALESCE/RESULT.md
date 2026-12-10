# Tiny decoded-window budgets: zero admitted hits does not mean zero value

7,200 exact concurrent native ranges plus exact signed warm primers across two independent Go ELF/PE tools, 2/8 simultaneous readers, overlapping/disjoint windows, and both 256 KiB and 8 MiB. The literature links in PLAN motivate counting fill/joins separately from hits and keeping an A/A control. Fresh decoded-window cache per burst; thread timing is local, not WAN latency.

At 256 KiB, normal windows could not stay resident. Yet six repeated eight-reader same-range bursts produced 41–42 joins on stock, typically six or seven shared fills and **zero retained bytes**. The bypass eliminated all those decoded-window fills but allocated about 24% more on ELF and 19% more on PE. With spread-out eight-reader bursts there were no joins; direct bypass cut allocation only ~4%. Timing and A/A overlap, especially tails, so do not infer a universal speedup. At 8 MiB the candidate correctly falls back to incumbent eligibility.

Keep the default and reject blanket oversized-window bypass. These measurements distinguish native request allocation from window fill bytes; neither is a physical-disk or network-byte claim.
