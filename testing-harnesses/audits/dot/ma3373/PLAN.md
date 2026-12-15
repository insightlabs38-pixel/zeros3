# MA3373: put the single-pass age prototype under dense selection

MA3372's initial native rows often selected at most one
version. Test 0/1/3/6/8 old entries **within each** persisted
eight-version row, both without protected tail and with two
versions protected. Alternate head/tail expiration, ties,
legacy time and nonmonotonic clocks. Compare stock, ordinary
append, and reserve up to eight slots on the first selection.
Do not allocate that slice when no version can be selected.

Require each plan to match exactly before interpreting dense
allocation or time. A production candidate must not buy the
no-selection gain by punishing all-old retention populations.
