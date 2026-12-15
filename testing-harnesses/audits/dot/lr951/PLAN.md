# LR951: postorder witness vs second metadata archive reads
Test a reference only, not a proposed default or a format. Native
encoder emits all leaves in logical order then levels of parents. For
each owned decoded frame, hash/uniqueness verification remains; leaves
check canonical keys and values in order, parents consume unique
same-height child summaries with matching first keys, row counts and
contiguous intervals, and only the bound root may remain. Price the
exact raw payload re-read opportunity and peak retained first-key
bytes. Stock physical-order independence is a compatibility
constraint: a valid reordered frame stream must take a fallback,
not return an integrity error. The witness is a controlled model;
it is not a full disk verifier, nor evidence of wall time.

Read [the November 2026 COSE MMR work-in-progress draft](https://datatracker.ietf.org/doc/draft-ietf-scitt-receipts-mmr-profile/)
§§3 and 9 and [FAST 25 scalable integrity checking](https://www.usenix.org/conference/fast25/presentation/burke).
The former uses a binary positional postorder, unlike ZeroS3's
all-leaves-before-parents physical order; do not import its stack
bound. The latter motivates separating integrity compute from I/O
but measures online cloud disks, not this exact checkpoint check.
A negative bound here is important: long first keys can consume
more RAM than the report before the first parent can release them.
