# MA2915 · Can grouped point reads use caller scratch for small frames?

The real pin decoder improvement shrank at the signed boundary.
Separately price the raw frame allocation: carry a caller-owned
192-byte scratch through a grouped point read and both normal
reload attempts, using the original allocation for larger frames.
Only authLoad (which consumes its input into a decoded record)
uses scratch. The raw migration caller still gets owned bytes.
Keep both CRCs, read locking, typed ownership and all retry paths.

Compare against closed DF91 in an actual ext4 signed store with
one-piece, wide and non-authority controls. Report how many reads
used scratch, independently verify all 21,504 exact signed ranges,
and hold any gain if Go makes that array escape or wider traffic
regresses. Do not pool or borrow decoded mutable slices.
