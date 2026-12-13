# MA2601: qualify directory recovery on final DF88

The read-only final DF88 commit is 7359d680a003548b6d5b30f6fac89a08353f1946
(engine 534f2779a796faab95f6c4f7f47b0a513de2fa9b). The candidate
engine is 1927e5bc72ba0fa4e7a40de49fbb5d3f19f353cf. No writes
to the owner's branch or to research/next.

- Lost-reply control: stock output has three total same-ETag
  versions per file instead of two. Candidate produces two in
  clean, reply lost, and request never arrived. Exact bytes in all.
- Upload-failure control: stock rescan publishes the truncated
  source and reports -1 reused chunks, 6 missing out of 5, and
  278,738 uploaded vs 262,144 logical bytes. Candidate keeps
  the prior destination, reports one failed file, and syncs the
  unchanged sibling with exact non-negative accounting.
- A concurrent same-ETag metadata write also survives
  the interrupted upload retry. Normal single-file semantics
  and clean directory outcome remain unchanged.
- On legacy peers, lost existing-object acknowledgements with
  no comparable new generation remain explicitly unresolved;
  do not issue an unguarded second write. No disk-format change.

Pinned upstream red controls and the candidate's ten focused
and six race groups are preserved below. This is a focused
qualification, not a clean full suite or a candidate merge.
