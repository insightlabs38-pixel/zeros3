# MA2443: qualify one zero-copy grouped multipart prefix expression

Change only the construction of a common-prefix string to a view of the already prefix-matched immutable key. It preserves byte order, delimiter, page continuation, grouping, and lock behavior; no cache or aggregate selector is included. MA2437 is the method benchmark. Qualify independently on plain DF84/85 using exact stock-vs-patch cursor comparisons, existing signed range/grouped behavior, producer identity, targeted races and both Linux builds.

## Verified qualification
Clean blob `9f9cfc719beb7a0b01e4b469032e166f4dfc29a9`, SHA-256 `ad56e21266ce4af3584fe0040767f8224ffcaa038df5d979142b161bf3329465`. Exact zero-fuzz patch reapplication, 640 stock-vs-patch cursor combinations, seven focused checks, four targeted races and both Linux builds passed. Preference remains for this narrow expression over the unrestricted aggregate. The separately tested bounded-group candidate does not ship in this patch.
