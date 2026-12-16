# MA4320: namespace delimiter seeks and cursor-copy factors
Factor retaining an already-owned current result key versus
copying it to cursor scratch, and monotone seeks that retain an
already-advanced layer or seek within the currently decoded page.
Never elide decoded-row validation or discard an already observed
iterator error. Compare four group sizes around the existing
eight-fold seek threshold and through wide cross-page runs, both
overlay and immutable checkpoint plus fresh writes. Exact signed
result and continuation; existing delimiter regressions in both
phases. Do not assume fewer iterator constructions improve time.
