# MA2857 — Apply static directory routing to real run binding

LR807 confirmed exact model lookups; MA2854 found a separate account array
gain at dense coverage and a cost when coverage is absent. Compare the
current method, ordinal accounts with the existing map, ordered binary
lookup, and a 12-bit fence. Charge exact tier/order/prefix validation and
fence construction. Binary/fence arms must fall back to the map if input
ordering or syntax is not suitable, including an out-of-order duplicate.
Price all arms on native V2 packs, with fresh and warm identities,
invalid and unknown placements, sparse and dense runs, and exact output.
