# MA1036: gated rank coverage on independent inputs

Decision: hold, not a product patch. Integrated DF65/66 097a411. Preserved prototype uses a 50% work-avoidance gate and large-cardinality heap. Rank ties, shares, same-key extras and bitset contract unchanged.

- Full rank contents matched on 100 holdout leaf cases. Neither the Git/libarchive leaf benchmark nor the synthetic controls triggered the reverse traversal at this gate. The heap by itself lowered some synthetic allocations; ordinary real allocation was essentially unchanged.
- All 36 dry/apply native state hashes matched (same options, encodes, selected state, changes and apply count), alongside 72 verified signed 4 KiB responses and reopened contents. The new traversal triggered just 12 of the 192 candidate-arm rank calls, one rank per real invocation. No repeatable full-optimizer benefit; libarchive dry-run median was noisier/slower.
- First native harness assumed apply had to encode; actual apply legitimately reused its dry plan and returned zero fresh encodes while materializing 14 records. The corrected assertion requires encodes on dry and actual apply success. Initial raw result retained and already-completed leaf not repeated.
- Kept MA1034's useful forced-inversion measurements for later rank mix profiling. Do not tune the gate down and declare it qualified using the same two holdouts.
