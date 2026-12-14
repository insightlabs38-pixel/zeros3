# MA3270: Share one successful physical piece read during a proof pass

Laboratory change on exact DF97/98: reuse an in-flight verified
piece by digest and expected length inside the existing pass-local
pool. Nothing persists across passes. A failed loader is not
remembered or shared as another proof's error; a waiting proof
retries from its own context. Full-body SHA-256 work is unchanged.

The [controlled predecessor](../ma3264/README.md) made eight
storage calls when eight independent proofs met at a cold shared
piece. In this trial they make one call and all eight complete
body hashes remain exact. The serial control still makes one.
The failed-leader control checked one failed call and one verifying
follower retry, retaining only the success. The original DF97
healthy/damaged-base proof contract runs with the mode enabled.

Pass-local sharing is not a public serving cache or a new format.
It only changes duplicate overlapping reads; the test forces that
overlap. [MA3274](../ma3274/PLAN.md) measures real shared and disjoint
pins and the normal depth-first body pass without timing gates.
No performance or default claim outside the controlled case.
Normal and race passed all three focused groups, including
DF97 healthy and damaged-base complete-proof comparisons.
