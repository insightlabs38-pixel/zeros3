# LR415: SST benefits more from a retained typed recipe than from extra prefixes

Rebased MA866's checked range-only parse on integrated DF65/66, then used three real packed archive roots, including two 8,192-block wide SSTs. Exact bytes and physical range statistics matched across 1,620 local native reads, including tail/short controls. No changes to block formats or native whole replay.

One checked fresh parse used ~69% of the serialized adapter's allocated bytes on both wide corpora. Reusing the typed plan used ~28–29%; CPU favored reusable plans in every wide paired round, but one plain unchanged arm was a large outlier. Retaining both prefix vectors adds 131,088 B per wide recipe and only lowers the allocation ratio another ~1.3–1.5 percentage points. Prefix CPU was mixed after typed reuse. This is strong local evidence for typed reuse, not for allocating both vectors by default. MA1108 tests real signed admission and shared-cache limits.
