# MA3958 / MA3968: real archive memory factorial

Four genuine checkpoint archives on ext4: short high-entropy keys
and hierarchical keys, 80 and 1,536 rows. The valid single-page
control stays included. All four arms preserve exact archive root,
bytes read, frame counts and both hash passes during authoritative
verification; normal and race confirm all shapes and stock controls.

| Rows and keys | Stock allocated | Frame only | Owned-key only | Both | Calls stock → both |
|---|---:|---:|---:|---:|---:|
| 80 short (one page) | 113,752 B | 105,560 B | 113,112 B | 104,920 B | 497 → 417 |
| 1,536 short | 988,728 B | 817,336 B | 976,440 B | 805,048 B | 9,376 → 7,813 |
| 80 hierarchical | 113,488 B | 107,088 B | 110,392 B | 103,992 B | 505 → 423 |
| 1,536 hierarchical | 1,038,984 B | 908,792 B | 1,038,616 B | 908,440 B | 7,865 → 7,797 |

Seven warm paired rotations. Both arms together reduce cumulative
allocation 18.6% on the short 1,536 rows and 12.6% on the
hierarchical 1,536 rows. Real warm elapsed wins were 3/7 and 4/7
there, so do not claim an archive speedup. Frame reuse mainly saves
allocated bytes; owned-key decoding mainly removes allocation calls
for short keys. First-scan calls remained 2/56/6/48. The clean
one-stamp bundle is MA3956; no format, policy or I/O suppression.
