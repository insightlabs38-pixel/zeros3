# MA2754: sealed standalone all-live group guard

Apply against exact owner engine
`fdb3c553890488ad1c9da2f38c94a96513e60944`. Keep derived frame-byte
and tomb-presence metadata during append/reload; decline only
full sealed groups made entirely of current records. The nontomb
guard does not disable the explicit forced-compaction threshold,
and old underfilled, obsolete-frame and tomb handling stay on
their existing paths. No body, index or seal format changed.

All four native MA2750 controls passed again with the standalone
patch. At default group size, no writes before or after reopen;
all 56,000 record bytes matched. Useful growth/tomb compaction
and exact logical receipts held. Eight focused and eight race
groups passed, including real B9 object, fault, concurrent and
online checks. Source stamp regenerated, closure hashes stayed
unchanged, zero-fuzz reapply and both Linux builds passed.

[MA2750](../ma2750/README.md) is the paired performance receipt.
This skips redundant maintenance, not explicit store verification.
