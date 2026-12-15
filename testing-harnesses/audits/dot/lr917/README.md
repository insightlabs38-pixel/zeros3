# LR917: checkpoint recheck liability after writes go quiet

[WOFS, OSDI 2025](https://www.usenix.org/system/files/osdi25-pan.pdf)
§§4.1, 4.5 separates coarse location from package validation.
[XLL, NSDI 2026](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
§§3–4 separates durable byte ownership from bounded replay.
[SwitchFS, EuroSys 2026](https://dong.mk/static/papers/26eurosys26spring-switchfs-xu.pdf)
§5 keeps durable WAL authoritative while allocating aggregation work
to a separate trigger. Each uses a different persistence protocol;
none licenses changing the ZeroS3 acknowledgment boundary or
omitting authenticated unit/frame comparisons.

Run `node model.mjs`. Keeping checkpoint size and service time
constant, rechecking after a successful generation is free when
debt stays below threshold or a write would have triggered the
same generation anyway. With 12 service ticks and 16 abstract
journal units of price, two delayed bursts finish with 25/49
uncovered units versus zero after one additional generation.
That adds 12 more ticks of busy time in each case. A slow build
on the dense burst adds 32 ticks; retries do not make the
checkpoint free. These are modeled work counts, not milliseconds,
throughput or proof that a live default is safe.

MA3386 tests missing notification on multipart mutation. MA3388
separately tests notification lost while busy. Hold combinations
and global knob changes until actual restart, retry, quiet and
sustained-writer checks. Model neither rollback nor shutdown.
