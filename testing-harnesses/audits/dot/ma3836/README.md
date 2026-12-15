# MA3836: CAR geometry without constructing a varint

All selected range bytes, expected index memo ownership and binary varint
widths agree in normal and race. Results below use the 1,537-reference
control; allocations are per range. Timing is the five paired-round
median in normal, not signed endpoint speed.

| Warm state and range | Original bytes | Width only | Original / width median |
|---|---:|---:|---:|
| Parsed CAR1, late | 14,176 | 1,888 | 52.34 / 8.75 µs |
| Index-hot CAR2, header | 12,512 | 224 | 26.94 / 4.76 µs |
| Index-hot CAR2, trailer | 24,800 | 224 | 51.72 / 8.91 µs |
| Index-hot CAR2, across boundary | 25,968 | 1,392 | 61.05 / 14.17 µs |

With a parsed but not index-hot v2 table, the eager-index control already
spent 527,544 B on the header and the width-only arm still spent 502,952 B.
Lazy index alone spent 12,512 B there, and both changes spent 224 B.
The two changes address independent allocation sources. Whole-object
elapsed had only one observation per case and is not a selection result.
MA3864 separately qualifies a toggle-free width-only patch with public
signed CARs. No retained table or fence and no change in encoded bytes.
