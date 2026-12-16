# MA4092: qualified exact delta envelope and residual-lane sizing

One clean producer stamp from pristine DF110/111. Derive stock
comparison functions from the pinned read-only source. JSON and
relocation cases compare encoded frame bytes, base references and
decoded copy layout exactly at 300 KiB and 2 MiB across coding,
dictionary, residual and demotion controls. Native durable v3
publication, reopen/deep verification, exact signed whole/ranges,
normal/race, both Linux builds and forward/inverse proofs passed.

[MA4068](../ma4068/RESULTS.md) measured about 102 MB less allocated
on one tensor-history planner, but mixed-history timing was not
a win. This patch does not include deferred v1 frame construction,
demotion preflight or shift recoding. Keep it independent; use the
ongoing soft-heap-target experiment for decisions about wider use.
