# MA2577: check the original DF88 lifetime coverage on the shared-handle fix

After the independent MA2575 fix passes its own two-handle
and root-drain tests, run the seven unmodified owner tests from
exact section-1 preview d393d9458c (test blob
54aa714be0f3bfb19ecc7ca40045a0271ce68fac), plus the five focused
race cases. These cover the existing reservation fence, failures
or short reads, active/admitted closure, overlapping settle and
warm restart. The new lease must not change final close's ability
to cancel or drain its own work. No tests or code on the owner's
branch are rewritten.

All seven focused owner tests and all five selected race tests
passed on the exact MA2575 candidate. This includes shutdown
admission, short/failing response cancellation, settling while
closing, and a warm restart after read-ahead. It is targeted
section-1 coverage, not completion of DF88 or its mandatory
qualifying lanes.
