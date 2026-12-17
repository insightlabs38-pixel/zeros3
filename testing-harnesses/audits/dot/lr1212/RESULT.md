# LR1212: cursor reuse beats the wide scalar cut but not the zero case

The new exact Go arm preserved every one of 28,812 group compositions/caps against the pinned incumbent, allocated zero, and improved wide accepted groups to 800 ns versus 1,385 / 1,475 ns stock. Early rejects stayed essentially flat (48.7 versus 48.5 / 48.1 ns). Single-request time moved to 5.50 from 4.93 / 5.02 ns; empty-record groups to 166 from 142 / 136 ns. The prior full one-sum rewrite reached 848 ns wide and had a lower 140 ns empty-group median in this rerun.

Do not conflate either scalar change with fewer durability waits or faster signed PUTs. Neither uniformly dominates. Hold selection until a real trace shows how often accepted record-heavy submissions share this lock, and only then test an explicitly guarded arm on mixed J2 traffic.
