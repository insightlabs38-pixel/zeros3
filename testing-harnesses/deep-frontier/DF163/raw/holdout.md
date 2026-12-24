| run | case | arm | wall ms (range) | server CPU ms | client CPU ms | on the wire MB | written MB | n |
|---|---|---|---|---|---|---|---|---|
| ho-bin | edit | compose | 30 (28-31) | 60 | 2 | 0.14 | 0.30 | 3 |
| ho-bin | edit | download | 62 (55-65) | 80 | 63 | 26.22 | 0.30 | 3 |
| ho-bin | edit | multipart copy | 63 (60-70) | 100 | 31 | 11.58 | 0.52 | 3 |
| ho-bin | edit | sync of a local copy | 66 (61-69) | 60 | 19 | 0.32 | 0.30 | 3 |
| ho-bin | shard | compose | 37 (36-45) | 80 | 3 | 0.08 | 0.92 | 3 |
| ho-bin | shard | download | 86 (82-87) | 100 | 96 | 29.11 | 0.92 | 3 |
| ho-bin | tree to tar | compose | 42 (40-43) | 90 | 1 | 0.00 | 1.01 | 3 |
| ho-bin | tree to tar | export and PUT | 83 (69-88) | 90 | 90 | 29.27 | 1.01 | 3 |
| ho-bin-t | tree to empty | bundle | 332 (310-334) | 400 | 24 | 6.32 | 14.54 | 3 |
| ho-bin-t | tree to empty | transfer | 77 (71-84) | 90 | 72 | 14.55 | 14.59 | 3 |
| ho-bin-t | tree to empty | transfer -wire-link-mbit 100 | 128 (126-130) | 110 | 161 | 11.97 | 14.59 | 3 |
| ho-bin-t | tree to objects | bundle | 312 (297-322) | 404 | 20 | 6.32 | 0.10 | 3 |
| ho-bin-t | tree to objects | transfer | 11 (10-12) | 10 | 5 | 0.04 | 0.05 | 3 |
| ho-bin-t | tree to objects | transfer -wire-link-mbit 100 | 14 (13-15) | 10 | 7 | 0.03 | 0.05 | 3 |
| ho-bin-t | tree to older | bundle | 293 (287-315) | 360 | 22 | 5.86 | 13.40 | 3 |
| ho-bin-t | tree to older | transfer | 69 (67-75) | 80 | 57 | 13.41 | 13.44 | 3 |
| ho-bin-t | tree to older | transfer -wire-link-mbit 100 | 118 (115-132) | 90 | 150 | 11.19 | 13.44 | 3 |
| ho-bin-t | volume to empty | bundle | 349 (342-355) | 448 | 26 | 6.71 | 14.76 | 3 |
| ho-bin-t | volume to empty | transfer | 95 (95-109) | 120 | 78 | 14.83 | 14.80 | 3 |
| ho-bin-t | volume to empty | transfer -wire-link-mbit 100 | 175 (172-200) | 130 | 276 | 12.53 | 14.80 | 3 |
| ho-bin-t | volume to older | bundle | 353 (342-450) | 452 | 23 | 6.52 | 13.55 | 3 |
| ho-bin-t | volume to older | transfer | 93 (87-96) | 120 | 75 | 13.62 | 13.59 | 3 |
| ho-bin-t | volume to older | transfer -wire-link-mbit 100 | 163 (160-167) | 130 | 243 | 11.76 | 13.59 | 3 |
| ho-text | edit | compose | 42 (41-47) | 100 | 1 | 0.14 | 0.39 | 3 |
| ho-text | edit | download | 81 (78-82) | 120 | 72 | 42.30 | 0.39 | 3 |
| ho-text | edit | multipart copy | 84 (71-92) | 160 | 42 | 13.66 | 0.83 | 3 |
| ho-text | edit | sync of a local copy | 102 (102-111) | 90 | 28 | 0.42 | 0.39 | 3 |
| ho-text | shard | compose | 103 (94-106) | 170 | 35 | 1.64 | 21.05 | 3 |
| ho-text | shard | download | 260 (235-276) | 270 | 362 | 45.61 | 21.05 | 3 |
| ho-text | tree to tar | compose | 77 (71-78) | 170 | 1 | 0.00 | 21.27 | 3 |
| ho-text | tree to tar | export and PUT | 154 (134-170) | 170 | 163 | 45.52 | 21.27 | 3 |
| ho-text-t | tree to empty | bundle | 351 (349-360) | 466 | 24 | 7.91 | 21.64 | 3 |
| ho-text-t | tree to empty | transfer | 107 (103-111) | 150 | 96 | 21.71 | 21.69 | 3 |
| ho-text-t | tree to empty | transfer -wire-link-mbit 100 | 238 (232-248) | 220 | 395 | 9.43 | 21.69 | 3 |
| ho-text-t | tree to objects | bundle | 361 (360-373) | 483 | 25 | 7.91 | 0.42 | 3 |
| ho-text-t | tree to objects | transfer | 19 (17-21) | 20 | 6 | 0.41 | 0.41 | 3 |
| ho-text-t | tree to objects | transfer -wire-link-mbit 100 | 24 (24-25) | 20 | 16 | 0.40 | 0.41 | 3 |
| ho-text-t | tree to older | bundle | 93 (88-113) | 112 | 8 | 1.13 | 4.01 | 3 |
| ho-text-t | tree to older | transfer | 53 (49-55) | 50 | 27 | 3.99 | 4.01 | 3 |
| ho-text-t | tree to older | transfer -wire-link-mbit 100 | 112 (109-114) | 60 | 83 | 1.36 | 4.01 | 3 |
| ho-text-t | volume to empty | bundle | 363 (361-391) | 494 | 26 | 8.14 | 22.82 | 3 |
| ho-text-t | volume to empty | transfer | 135 (131-137) | 180 | 114 | 22.94 | 22.87 | 3 |
| ho-text-t | volume to empty | transfer -wire-link-mbit 100 | 259 (248-263) | 240 | 437 | 10.60 | 22.87 | 3 |
| ho-text-t | volume to older | bundle | 305 (299-314) | 411 | 18 | 5.09 | 5.26 | 3 |
| ho-text-t | volume to older | transfer | 57 (53-61) | 60 | 36 | 5.29 | 5.30 | 3 |
| ho-text-t | volume to older | transfer -wire-link-mbit 100 | 133 (127-135) | 70 | 106 | 1.76 | 5.30 | 3 |
| ho-text20 | edit | compose | 83 (82-87) | 90 | 2 | 0.14 | 0.39 | 3 |
| ho-text20 | edit | download | 114 (114-120) | 120 | 77 | 42.30 | 0.39 | 3 |
| ho-text20 | edit | multipart copy | 185 (185-192) | 150 | 30 | 13.66 | 0.83 | 3 |
| ho-text20 | edit | sync of a local copy | 214 (212-216) | 100 | 36 | 0.42 | 0.39 | 3 |
| ho-text20 | shard | compose | 177 (177-184) | 160 | 38 | 1.64 | 21.05 | 3 |
| ho-text20 | shard | download | 2219 (2202-2231) | 350 | 512 | 45.61 | 21.05 | 3 |
| ho-text20 | tree to tar | compose | 114 (111-115) | 170 | 2 | 0.00 | 21.27 | 3 |
| ho-text20 | tree to tar | export and PUT | 188 (181-202) | 170 | 120 | 45.52 | 21.27 | 3 |
