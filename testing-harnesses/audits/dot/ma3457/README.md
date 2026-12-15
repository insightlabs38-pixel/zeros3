# MA3457: sealed checked-range redo allocation patch
Standalone on DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
For a usable contiguous redo range at least 64 KiB, reserve the
exact length, preserving data, single write, truncation and sync.
Smaller ranges retain original growth. No persistence change.

Seven ordinary/six runtime race groups passed, including small
and large actual missing journals, same owner/signed bytes,
old gap/refusal and seal-sync behavior. Both Linux builds and
exact inverse passed. [MA3452](../ma3452/README.md) measured about
1.55 MB less allocation per 4,096-unit lost-journal reopen.
A/A controls disqualify a general CPU or timing claim.
