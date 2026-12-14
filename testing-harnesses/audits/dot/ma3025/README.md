# MA3025 · One buffer choice preserves short-catalog savings

Choose once per scan, under a bounded memo lookup, and fall
back to 256 KiB for large or mixed catalogs. Short homogeneous
legacy allocation 281.6→84.9 KB; paged 334.3→150.0 KB, all six
pairs. The mixed short-first increase fell from MA3023's 22%
to 1.3%, the same as its A/A. Mixed late selection and wide
legacy allocation stayed near baseline. The >64-file control
takes the existing allocation size without walking memos; its
timing varied so no general speedup is claimed.

All 108 scan outputs and 12 signed replies matched. Page
corruption and same-ID replacement still reran the exact
proofs. Scope the change to warm short catalogs only.
