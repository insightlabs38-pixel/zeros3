# MA1385: build the qualified cursor's seek key only once

Additive experiment on MA1378. Join bucket and raw-byte prefix successor in one step instead of allocating a prefix-end string and then allocating the namespace key. Existing cursor placement and eight-fold threshold are unchanged. The separately stamped boundary test matches ordinary behavior for empty prefixes, UTF-8, trailing 0xff bytes and all-0xff boundaries.

Synthetic dense long groups: 326,942→230,940 allocated bytes per measured page; median 617→575 µs (5/7 faster). Flat and shallow group allocation was effectively identical, with mixed timing. All measured pagination comparisons at 1/31/1,000 items matched exact results. Keep this as an experimental dense-long-prefix improvement, not part of the qualified MA1386 bundle or a broad claim against the short release paths measured in MA1383.
