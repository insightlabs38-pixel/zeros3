One round of the held-out text runs on the combined engine (DF160-DF163), as a check that raw/holdout.md still holds:

| run | case | arm | wall ms (range) | server CPU ms | client CPU ms | on the wire MB | written MB | n |
|---|---|---|---|---|---|---|---|---|
| combined | edit | compose | 46 (46-46) | 110 | 2 | 0.14 | 0.39 | 1 |
| combined | edit | download | 86 (86-86) | 120 | 76 | 42.30 | 0.39 | 1 |
| combined | edit | multipart copy | 90 (90-90) | 160 | 51 | 13.66 | 0.83 | 1 |
| combined | edit | sync of a local copy | 104 (104-104) | 100 | 29 | 0.42 | 0.39 | 1 |
| combined | shard | compose | 95 (95-95) | 160 | 33 | 1.64 | 21.05 | 1 |
| combined | shard | download | 272 (272-272) | 260 | 371 | 45.61 | 21.05 | 1 |
| combined | tree to tar | compose | 78 (78-78) | 170 | 1 | 0.00 | 21.27 | 1 |
| combined | tree to tar | export and PUT | 147 (147-147) | 190 | 133 | 45.52 | 21.27 | 1 |
| combined-t | tree to empty | bundle | 435 (435-435) | 548 | 25 | 7.91 | 21.64 | 1 |
| combined-t | tree to empty | transfer | 119 (119-119) | 160 | 121 | 21.71 | 21.69 | 1 |
| combined-t | tree to empty | transfer -wire-link-mbit 100 | 262 (262-262) | 220 | 406 | 9.33 | 21.69 | 1 |
| combined-t | tree to objects | bundle | 372 (372-372) | 487 | 27 | 7.91 | 0.42 | 1 |
| combined-t | tree to objects | transfer | 21 (21-21) | 30 | 8 | 0.41 | 0.41 | 1 |
| combined-t | tree to objects | transfer -wire-link-mbit 100 | 27 (27-27) | 20 | 19 | 0.41 | 0.41 | 1 |
| combined-t | tree to older | bundle | 94 (94-94) | 125 | 6 | 1.13 | 4.01 | 1 |
| combined-t | tree to older | transfer | 58 (58-58) | 60 | 32 | 3.99 | 4.01 | 1 |
| combined-t | tree to older | transfer -wire-link-mbit 100 | 116 (116-116) | 80 | 84 | 1.45 | 4.01 | 1 |
| combined-t | volume to empty | bundle | 393 (393-393) | 522 | 26 | 8.14 | 22.82 | 1 |
| combined-t | volume to empty | transfer | 125 (125-125) | 170 | 106 | 22.94 | 22.87 | 1 |
| combined-t | volume to empty | transfer -wire-link-mbit 100 | 271 (271-271) | 240 | 449 | 10.39 | 22.87 | 1 |
| combined-t | volume to older | bundle | 306 (306-306) | 401 | 18 | 5.09 | 5.26 | 1 |
| combined-t | volume to older | transfer | 62 (62-62) | 60 | 43 | 5.29 | 5.30 | 1 |
| combined-t | volume to older | transfer -wire-link-mbit 100 | 133 (133-133) | 60 | 104 | 1.98 | 5.30 | 1 |
