# LR614: Factoring the exact rolling recurrence

Let P be DF79's existing multiplier and w=16 its window width.
The existing update is `(h - (out+1)*P^(w-1))*P + (in+1)`. Over the
same unsigned 64-bit arithmetic this equals `h*P + (in - T[out])`
where `T[out]=(out+1)*P^w-1`. The term from the two changed bytes can
be computed independently of the current hash. A 256-entry uint64
table costs 2 KiB; whether it saves CPU against multiplication is a
cache/architecture question, not a semantic result.

`node check-arithmetic.mjs` compares the complete multiset and the
smallest distinct results on 600 deterministic inputs, four lane
counts (including uneven partitions) and four requested output sizes.
The hosted checkpoint matched 901,820 enumerated windows and 9,600
checks; P^16 was 0xf53f7dff42a4f4c1. An additional exhaustive byte-pair
control matched 458,752 cases over seven representative uint64 states.
Native stage timings are an independent qualification, not inferred
from this arithmetic oracle.
