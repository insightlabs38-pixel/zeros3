# MA3658: retained version point lookup on DF104/105

Reapplies the DF94 MA3116/MA3108 approach rather than claiming
a new algorithm. Immutable rows are scanned and fully checked
but only the requested version is materialized. The mutable
and frozen layers keep their precedence; a tombstone cannot
resurrect a disk row. A malformed row still returns the legacy
decoder's original error and preserves its classification.
No stored layout, response format, or verification change.

Eight focused groups, seven race groups and Linux amd64/arm64
builds passed. Each runtime lane matched 320 lookups over four
persisted widths (8, 64, 512, 2,048), checked restores after
reopen in all four width subtests, read five exact signed
historical descriptors and checked one signed miss. The
copied summary's literal "restored bodies=3" is stale;
the four width subtests contain the actual body assertions.
An extra oracle matched 673 valid and malformed payload cases
against the original decoder, including legacy timestamp
error text. Isolated prior performance is not yet current
evidence; MA3666 prices the exact route on DF106/107.
