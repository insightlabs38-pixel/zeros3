# MA4250 (after MA4234): pricing does not know verified-cache residency

MA4234 compares disabled vs 32 MiB shared verified chunk cache. It
changes the representation for archived version one at diagnostic
weight 360, so do not assume the same capacity/value curve by family.
Pythia's replacement serves through structured representation code;
OLMo's replacement has no authority record. Distinguish their
actual cache paths before widening a policy.

With output representation pinned per mode, reopen the same sealed
holdout serially for 0/1/2/4/8/16/32 MiB cache capacities, keeping
decoded-object/window options and parsed cache independently fixed.
The chunk cache has 16 equal shards, so charged record eligibility
depends on entry size and shard, not aggregate budget alone. Report
first pass, second and steady, separately with a signed competing
latest object between archive passes. Derive hits, retained bytes,
admissions, evictions, and native read counts; verify old source
digest and signed/exact bytes. Keep physical footprint fixed and
state whether re-open resets admission history. Separate MA4248's
copy elimination from changes in whole-chunk span admission.
