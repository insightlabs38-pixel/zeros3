# MA3740: price table backing pinned by a cached ZIP seeker

A ZIP seeker caches a closure over one entry's encoded unit slices.
Those slices reference the aggregate verified table, including other
entries. If the table itself was not admitted but a smaller seeker
was, the seeker's charge need not reflect the backing it pins. Keep
parse order and checked bytes unchanged; measure optional copying of
only that seeker's unit bytes when they use up to one fourth of the
backing and the seeker will be admitted.

Require real inventory first: a fitting indexed entry, table not
admitted, seeker still admitted, exact compressed bytes. Use official
wheel sequences unchanged if they reach the condition, and a separately
marked stress archive preserving original compressed entries plus broad
metadata to force the pressure. A warm table-admitted arm must not copy.
The labeled retained backing is a structural ownership observation,
not whole-cache RSS. Do not change default charging or copy when proof
of pressure or value is missing.
