# MA2921 · Qualified bounded authority seal scratch for full reopen

This clean increment reuses only bounded, non-escaping CRC input
and value-only seal rows across a multi-file reload. Point refresh,
torn/active inputs, formats, validation, and signed read behavior
are unchanged. Raw scratch is limited to 1 MiB; row scratch to
16,384 entries. Single-file opens retain the existing path.

[MA2917](../ma2917/README.md) measured 5.7% less full warm reopen
allocation at the default group size and 13.6% less on real small
groups, against MA2909. This clean patch passed eight normal and
eight race groups: two genuine 24,000-pin ext4 trees, 288 exact
signed ranges each, unchanged frame/history behavior and producer
identity. Linux amd64 and arm64 built.

Use the full patch against original closed DF91, or the incremental
patch onto exact [MA2909](../ma2909/README.md). Do not combine
source-stamped patches by hand. No proposed group-size change
or cold media speedup. Reproduce with `bash ma2921/run.sh`.
