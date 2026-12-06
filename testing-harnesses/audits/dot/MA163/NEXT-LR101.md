# LR101 next: bounded part-number selection and lock hold time

Study recent static/dynamic integer index and bitmap evidence. Compare the
native ListPartsPage sort under the store lock with fixed-size transient
bits, a bounded dense direct probe with bitmap fallback, and sorting an
immutable snapshot after unlock. Test sparse and dense valid part maps from
durable replay, tiny/late/wide queries and concurrent replacements. No
persistent bitmap until read/write cost is measured. Preserve cursor/error
ordering and exact returned committed part identity.
