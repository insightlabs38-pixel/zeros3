# MA2862 — Ordered final sweep is exact; retain separately

Against the 12-bit fence alone, direct last-ordinal grouping was
at parity on warm dense/half and used identical allocated bytes
in every lane. CPU improved 8.4% in seven of seven fresh half
pairs, and 10–13% in sparse lanes with five wins of seven each.
The clean dense patch excludes this optimization: the best gains
were not on its selected dense path.

All descriptors, paths, run bindings, and uncovered order matched
stock. Controls included a sorted duplicate with a missing last
path, restoration of that path, and a noncontiguous duplicate.
