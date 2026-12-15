# MA3724: price ZIP table backing versus cache charge

The parsed table stores slices into the concatenated, verified table and
one slice of unit headers per DEFLATE entry. Current derived cost counts
raw and skeleton lengths, a per-segment estimate, and a segment-array
estimate. It does not directly account for the table backing capacity or
the retained unit-header arrays. Measure the stock estimate alongside
a concrete backing-size estimate on authentic wheels. Use native element
sizes (not guessed layouts) and same exact records.

Compare four interleaved arms: stock A/B, backing-based charge, and
backing-based charge with bounded exact unit-header capacity. Reuse the
whole verified table, all validations and signed-independent exact range
checks. Price a quiet cache and admission boundaries, and record which
tables are actually resident and how often they are parsed. The revised
number is a per-entry estimate, not a heap limit: a live derived seeker
can separately pin table bytes, and other cache charges are unchanged.
Do not promote a default if correction introduces costly warm misses.
