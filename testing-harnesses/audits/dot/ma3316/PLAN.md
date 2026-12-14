# MA3316: Bound DF100 prune frame staging

Price two independent changes to the live prune path on DF99/100:
visit one canonical JSON frame at a time instead of retaining all
payloads, then bypass the parse round trip for its locally-built
typed payload only when its strings round-trip without Unicode
replacement. Use the same structural validator as replay. Route
noncanonical strings through the original parser, and keep format
raise, each durability cut, errors and partial-frame counts in
their original order. No format or checkpoint policy change.

Check frame bytes, grouping, malformed UUIDs and invalid UTF-8,
then actual DF100 checkpoint prune. Measure peak explicit payload
retention and total allocations separately on a large logical
removal list, not physical disk bytes or end-to-end prune latency.
