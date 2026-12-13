# MA2637: preserve live generations in actual native replica batches

The prepared point paths already carry the negotiated guard.
Ordinary native namespace batch planning separately captures
only the destination's ETag. Interpose a metadata-only update
or restore a previous manifest just before the original signed
batch is handled. Unlike the MA2633 receipt-loss case, this
operation receives valid per-object replies and must not need
any replay. Add the already-negotiated publication or version
guard to each pre-existing planned destination. Old peers
continue their existing ETag-only policy.

The baseline repeated both defects twice: the metadata
publication moved from sequence 3 to 4 and the deliberately
restored original moved from 4 to 5. The candidate preserved
sequences 3 and 4 respectively, recorded one failed key and
five successful keys, and left native disjoint behavior
intact. Old-peer and clean lanes retained their original
acceptance. Six focused and three race tests passed. This fix
is separate from the MA2635 ambiguous-reply policy.
