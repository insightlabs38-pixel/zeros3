# LR891: Model-based signed multipart lifecycle for detached reachability

[Jaber et al., OSDI 2026](https://www.usenix.org/system/files/osdi26-jaber.pdf)
motivate testing public outcomes against a bounded reference state
machine instead of comparing only two implementations that can share
a bug. Apply the approach to the independent live-upload and
committed-object state spaces. On seeded walks drive signed creates,
uploads/replacements, abort, one-part complete, and real reopen.
At every step compare exact visible uploads and parts, the ordered
multipart root tuples, and completed published bytes. Both stock
compact-run and detached captures must match the same reference.
No broad AWS compatibility claim, production changes, or latency claim.

Also hold an already captured scan at its first observer, commit
signed replace, abort, first part, completion, and create while it
waits, then verify the exact old and new root tuples independently.
This observes one capture cut under concurrent writes, not a
contention benchmark or a crash/power-loss claim.
