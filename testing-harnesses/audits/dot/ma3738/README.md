# MA3738: root ticket compaction finite oracle

Verified three stamped lazy FIFO thresholds against a separate
insertion-ordered live-map FIFO (without a retired-ticket queue).
Three seeds and three capacities covered 324,000 compared state
transitions: quiet replacements, dropped incarnations, mixed type
admissions, oversize rejects, pressure eviction and purge. Every
stamped step matched current membership, version and charged bytes.
Stock eviction disagreed under tight caps, but not at 32 KiB where
it instead retained 5,370–5,406 queued tickets at run high water.

The 256 threshold limited that 32 KiB high water to 448 tickets,
with about 6,000 inspected tickets over 17 sweeps. Threshold 64
lowered high water to 256 but needed 50 sweeps; 1,024 left more
than 1,200 tickets. These are model counts, not Go allocations or
benchmarks. Keep the native MA3722 price and signed fixture separate.
This does not change admission limits, file verification, root keys
or persistent state.
