# MA1977: Independent distinct-vector control for bundle plans

48 different verified object SHA values, all of their vectors
large enough for the two-entry experiment, 863 chunk occurrences
and 158 unique chunks. Seven rotations per mode. Every output
retains identical descriptor bytes, refs and full digest order.

Cumulative allocation stayed 0.373 MB. Stock phase CPU was
0.72 ms median, one entry 0.90 ms, and two entries 1.23 ms.
The small control does not support using the extra work for
every bundle. A conservative gate can bypass small plans and
disable itself on large plans without early exact repetitions.
