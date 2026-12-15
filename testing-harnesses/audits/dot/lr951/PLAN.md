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
