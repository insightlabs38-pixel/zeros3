# MA3303: Exact digest memo helps uniformly padded signed PUTs only

The serial per-object memo proves every input byte before reusing
a digest; sampled words are only rejects. An almost-uniform full
comparison failure disables the memo for the rest of that object.
Whole-object hashing, ETags, CAS writes and pipeline workers
are unchanged.

33,792 direct digest checks in each ordinary/race lane. Also
96 signed PUT/GET pairs across the lanes, with exact ETags,
whole returned bytes and every frozen chunk digest. Test data
and stock arms reuse a warm store. Median ordinary PUT times
across four A/B/A rounds (milliseconds):

| 4 MiB input | Stock / memo / stock |
|---|---:|
| Zeros | 12.91 / 11.68 / 12.97 |
| Near zero | 12.72 / 12.40 / 12.46 |
| Random | 12.67 / 12.35 / 12.31 |
| Original curl tar prefix | 12.94 / 12.61 / 12.72 |

Pure zero improved in all four aligned comparisons; other inputs
mixed, with one near-zero comparison 6.9% slower. Functional
race evidence is not a timing claim. Hold until actual sparse
images, cold stores and the normal large-object pipeline have
transfer evidence. No default or physical storage claim.

[Ordinary](raw/focus.log) · [Race](raw/race.log)
