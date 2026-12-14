# MA3016 · Adaptive equal-object subtable reservation

MA3014 halved equal-object diff CPU but still reserved a digest
table for every occurrence. Probe a short prefix on equal
lists to start smaller if few distinct digests appear. If the
first 256 rows have at least 192 unique digests, reserve the
known maximum as before. If a low-cardinality prefix later
reaches 1,024 unique digests, switch once to the normal
reservation so a phase change does not cause unbounded growth.

Measure against MA3014, not the old three-pass baseline. Add a
late shift from repeated to unique, preserve exact distinct
counts and original network/identity semantics. No change to
divergent inputs.
