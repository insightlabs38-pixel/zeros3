# MA2790: isolate authority piece addressing and offset allocation

One initial search plus an ordinal cursor avoids re-searching each
piece in a multi-piece ReadAt. A second experiment represents equal
positive piece sizes with a possible short last piece without an
offset slice. Irregular and zero-length control rosters still use
offsets. The JavaScript geometry oracle matched 112,000 cases, and
the Go extraction matched 21,000 exact short/whole/EOF reads across
all three arms, including sparse slices.

Local in-memory shim around the exact extracted reader; does not
measure authentication, store I/O, or S3 serving. Six rotating pairs.
For 128/1,024 equal-stride pieces with a short tail, uniform random
lookup used 0.524/0.510× measured wall time, six of six.
Constructor+read allocation across 4,096 calls went
4.65/34.0 MB → 0.459 MB. Eight-piece irregular random access was
1.182× (five losses), and wide irregular constructor timing was mixed.
The cursor-only change had mixed results and no allocation benefit.

Keep scoped candidates only. Test at least a minimum 128-piece
guard, equal stride with real source data, common small irregular
controls, and the shared-cache signed path before selecting any patch.
