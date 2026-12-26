# Placement (code/life.py, code/econ.py)
Hold-out: engine 4e31cb18, whose built-in policy sent old generations away; the final engine f40b3227 with the rule `history ~volumes cold` gave the same (below). Three runs at a time, so CPU is rough.

| set | local MB, end | byte-days | written by maintenance | CPU s | in the remote MB | all bytes |
|---|---|---|---|---|---|---|
| sympy tree | 18.9 to 9.6 (0.51) | 0.59 | 1.35 | 48 to 72 (1.50) | 14.6 | 1.28 |
| sympy volume | 16.5 to 9.4 (0.57) | 0.65 | 1.42 | 47 to 65 (1.40) | 16.1 | 1.55 |
| botocore tree | 62.6 to 17.3 (0.28) | 0.39 | 1.46 | 52 to 77 (1.49) | 65.7 | 1.33 |
| botocore volume | 63.9 to 17.7 (0.28) | 0.38 | 1.55 | 46 to 79 (1.72) | 67.7 | 1.34 |
| pandas tree | 25.0 to 11.9 (0.47) | 0.65 | 1.18 | 67 to 106 (1.58) | 20.0 | 1.27 |
| pandas volume | 29.8 to 13.9 (0.47) | 0.66 | 1.37 | 66 to 100 (1.51) | 23.8 | 1.27 |

Cost a month, new / pin; a generation read back is the remote's share of one of its generations

| set | ssd .08, s3-std | ssd .08, r2-std | ssd .08, r2-ia | ssd .08, s3-gir | disk .015, s3-std | disk .015, r2-std | disk .015, r2-ia | disk .015, s3-gir | even at remote/local price |
|---|---|---|---|---|---|---|---|---|---|
| sympy tree | 0.73 | 0.69 | 0.62 | 0.59 | 1.69 | 1.46 | 1.10 | 0.93 | 0.64 |
| sympy volume | 0.85 | 0.80 | 0.71 | 0.67 | 2.07 | 1.78 | 1.32 | 1.11 | 0.44 |
| botocore tree | 0.58 | 0.52 | 0.43 | 0.38 | 1.89 | 1.57 | 1.08 | 0.86 | 0.69 |
| botocore volume | 0.58 | 0.52 | 0.43 | 0.39 | 1.90 | 1.58 | 1.08 | 0.86 | 0.68 |
| pandas tree | 0.70 | 0.66 | 0.61 | 0.61 | 1.70 | 1.46 | 1.18 | 1.22 | 0.66 |
| pandas volume | 0.70 | 0.65 | 0.60 | 0.61 | 1.69 | 1.45 | 1.18 | 1.21 | 0.67 |

Final engine with the rule: MB local, remote, written

- sympy tree: 9.6, 14.6, 47.2
- sympy volume: 9.4, 16.1, 48.9
- botocore tree: 17.3, 65.7, 118.1
- botocore volume: 17.6, 67.5, 154.0
- pandas tree: 11.9, 20.0, 59.5
- pandas volume: 13.9, 23.8, 69.2

Reads of those stores, 20 ms, GETs: step: sympy tree, botocore tree, pandas tree; volumes likewise

- tree, open+first pass: 0 (40 ms), 0 (35 ms), 0 (23 ms)
- tree, second pass: 0 (3 ms), 0 (4 ms), 0 (1 ms)
- tree, pass +16: 0 (29 ms), 0 (34 ms), 0 (20 ms)
- tree, verify: 0 (13 ms), 0 (17 ms), 0 (9 ms)
- tree, first tree list: 0 (3 ms), 0 (7 ms), 0 (4 ms)
- tree, first tree export: 5 (345 ms), 19 (602 ms), 11 (472 ms)
- tree, first tree tar: 5 (306 ms), 19 (459 ms), 9 (482 ms)
- tree, first tree 20 files: 13 (260 ms), 1 (24 ms), 15 (282 ms)
- tree, middle tree list: 0 (3 ms), 0 (5 ms), 0 (4 ms)
- tree, middle tree export: 5 (336 ms), 8 (442 ms), 7 (420 ms)
- tree, middle tree tar: 3 (345 ms), 8 (151 ms), 5 (498 ms)
- tree, middle tree 20 files: 7 (155 ms), 5 (111 ms), 14 (256 ms)
- tree, head tree list: 0 (4 ms), 0 (5 ms), 0 (4 ms)
- tree, head tree export: 0 (218 ms), 0 (303 ms), 1 (275 ms)
- tree, head tree tar: 0 (98 ms), 0 (51 ms), 1 (185 ms)
- tree, head tree 20 files: 0 (3 ms), 0 (2 ms), 0 (19 ms)
- volume, open+first pass: 0 (30 ms), 0 (24 ms), 0 (25 ms)
- volume, second pass: 0 (4 ms), 0 (1 ms), 0 (2 ms)
- volume, pass +16: 0 (18 ms), 0 (20 ms), 0 (18 ms)
- volume, verify: 0 (5 ms), 0 (10 ms), 0 (8 ms)
- volume, first volume 20x4k: 8 (182 ms), 7 (164 ms), 8 (190 ms)
- volume, first volume export: 9 (1072 ms), 14 (1391 ms), 17 (1326 ms)
- volume, first volume whole: 9 (916 ms), 14 (1192 ms), 15 (1104 ms)
- volume, middle volume 20x4k: 8 (175 ms), 7 (153 ms), 8 (175 ms)
- volume, middle volume export: 3 (1035 ms), 6 (846 ms), 7 (1278 ms)
- volume, middle volume whole: 3 (760 ms), 5 (721 ms), 6 (1079 ms)
- volume, head volume 20x4k: 0 (1 ms), 0 (1 ms), 0 (3 ms)
- volume, head volume export: 1 (792 ms), 0 (646 ms), 1 (897 ms)
- volume, head volume whole: 1 (685 ms), 0 (649 ms), 1 (792 ms)
