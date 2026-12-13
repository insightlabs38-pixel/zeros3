# Inventory/publisher holdout

With one authority listing overlapping a burst of 64 durable
publications from an 8,192-record base, all 12 traces returned
sorted exact subsets, then all 8,256 records after reopen. Six
paired writer p95 ratios had a median of 0.451 (four lower, two
higher); the preregistered loss gate did not trigger. All six
candidate maxima were lower. This is a short burst rather than
a claim about sustained concurrent listing at large scale.

The first overlap probe checked before the list and could miss an
entire completed burst. The corrected control ensures that the
first list interval begins before releasing the writer and counts
completed publications during each interval. Preserve the initial
fixture miss, exact source, and corrected raw results.
