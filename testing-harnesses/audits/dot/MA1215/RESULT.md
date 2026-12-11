# MA1215: direct output for verified remote read-index rows

Reads each restartable block table and cited dictionary directly
into its existing serialized output slot, without a temporary copy.
Table length check, shared validator, body SHA, index row order and
producer keys are unchanged. Raw and decode paths are unchanged.

The exact DF69/70 comparator and clean patch emitted byte-identical
indexes in all tested alignments. In six alternating native pairs,
median allocated bytes were 657,496 → 542,872 for DEFLATE and
578,760 → 465,128 for LZRC. Raw allocation was unchanged; CPU
ranges crossed parity, so no throughput claim. Signed loopback
short ranges exercised both codec proofs unchanged.

Six scoped groups passed normally and with race detection, including
48 exact signed short ranges per run, real offload/recall, raw,
DEFLATE and LZRC reader spans, and producer identity. Linux amd64
and arm64 compiled; no ARM execution. The standalone DF69/70 patch
reapplies without fuzz and leaves producer keys unchanged.
