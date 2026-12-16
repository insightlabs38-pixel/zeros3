# MA4124: skip a disabled demotion trial, nothing else

Exact pristine DF110/111 owner aad58753eed8bee18da5e77d9fccb7a55d18a853.
In Go, the initializer of the original conditional called xdDemote
before checking whether the policy enabled it. Moving the guard
outside avoids the unused operation. Enabled demotion, residual
selection and wire code are identical. Does not take the more
complex lazy-demotion implementation held in MA4100.

Exact wire and frame reconstruction against immutable stock at
300 KiB and 2 MiB, with both demotion policy values, and exact
durable residual plus signed reads after reopen. Focus 5/5, race
4/4, both Linux builds and exact patch/inverse. Four rotated
disabled 300 KiB direct comparisons allocated a median 19.81 MB
stock vs 14.43 MB candidate. This is a narrow memory result, not
a whole-planner throughput or serving claim.
