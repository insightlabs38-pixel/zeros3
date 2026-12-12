# MA2063: exact frames and dictionary encoder bundle
Pinned checkout `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine
`99beabf9bca14bac8039635e081dfd5bdc99f6e3` after applying the bundle.
Combines MA2053 (frame bookkeeping), MA2060 (same-dictionary compressor reuse)
and MA2061 (rolling dictionary scoring), once, with fresh producer stamps.
The portable script applies with zero fuzz and checks both engine blobs.

The 144 archived envelope and ordered-layout digests match pristine behavior.
An independent native lifecycle test optimized nine actual release members,
published six framed records including 19 dictionary frames, and checked 54
signed whole and range HTTP responses before and after reclaim/reopen.
Cold format, priorities and encoder candidate tie behavior are unchanged.

This is an exact integration artifact, not a default performance promotion:
MA2058 found mixed whole-planner timing for frame bookkeeping (the nginx
incumbent lane slowed). MA2060 and MA2061 remain separately reusable if taking
a smaller portfolio. Optional dictionary gains do not generalize to every
planner. MA2059 and experimental local dictionaries/groups are excluded.

Race and canonical Linux builds passed (amd64 and arm64).
