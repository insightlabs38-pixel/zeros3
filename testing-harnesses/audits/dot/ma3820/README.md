# MA3820: independent zlib Git-history holdout

Twenty-seven pinned public source selections, independent strict Git
roster with 29 objects. REF and OFS variants have 14 deltas each;
the no-delta pack has none. Both verified compressed read geometry,
resolved original objects, stats and native Git IDs in ordinary
and race. The initially mislabeled no-delta pack was rejected and
is not included in timing.

No-delta streaming allocated 29,616 instead of 1,254,048 bytes,
a 97.6% reduction, in all seven paired normal runs. Median elapsed
was essentially unchanged (0.996x). REF and OFS streamed only 638
and 2,666 plaintext bytes and had no material allocation advantage.
This extends the Go result to an independent C history without implying
a benefit for ordinary delta-heavy packs. MA3848 keeps those loops untouched.
