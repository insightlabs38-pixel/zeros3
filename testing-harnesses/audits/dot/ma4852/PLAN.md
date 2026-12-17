# MA4852: use verified root geometry only as an allocation hint

Compare the earlier one-time reservation with a gated version: match the
already hashed root page's leaf count or sum of immediate child count
claims to the header, then reserve only after 1,024 actually checked rows.
Bound subtraction so an oversized child count can't wrap the hint. The
existing traversal, exact portable digest and original errors remain
authoritative; a matching root doesn't imply that later leaves exist.

Compare small/medium/wide complete signed snapshots, exact over-declaration
refusal, and a local matched-root fixture with a deliberately missing later
leaf. Price allocation, capacity and elapsed separately; no default if the
hint costs useful work or only improves a synthetic refusal.
