| workload | arm | n | import CPU ms / MB | commit CPU ms | commit wall ms | wall p95 | map MB | end MB | settled MB | head only MB | compacted | cold p50 / p95 ms | warm p50 / p95 | RSS MB | exact |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| ho-django | new | 3 | 262 (225-283) / 58.9 | 221 (217-234) | 202 (191-204) | 16.44 | 0.96 | 110.3 | 20.8 | 13.3 | 13.2 | 0.012 / 0.207 | 0.001 / 0.026 | 97 (91-102) | 51/51 |
| ho-django | pin | 3 | 278 (259-308) / 75.1 | 221 (176-239) | 184 (145-196) | 16.60 | 1.81 | 131.8 (131.8-132.2) | 28.6 | 15.8 | - | 0.033 / 0.133 | 0.002 / 0.010 | 100 (98-103) | 51/51 |
| ho-django | pinAA | 3 | 283 (253-294) / 75.1 | 199 (186-214) | 166 (151-179) | 15.24 | 1.81 | 131.8 (131.8-131.8) | 28.6 | 15.8 | - | 0.035 / 0.146 | 0.002 / 0.009 | 96 (95-100) | 51/51 |
| ho-entropy | new | 3 | 0 (0-1) / 0.0 | 73 (68-77) | 83 (82-90) | 5.63 | 0.65 | 21.8 | 22.1 | 21.0 | 21.0 | 0.006 / 0.068 | 0.000 / 0.006 | 35 (34-39) | 63/63 |
| ho-entropy | pin | 3 | 0 / 0.0 | 82 (71-84) | 89 (77-96) | 8.97 | 0.69 | 21.8 | 22.2 | 21.0 | - | 0.005 / 0.067 | 0.000 / 0.005 | 35 (35-36) | 63/63 |
| ho-entropy | pinAA | 3 | 0 / 0.0 | 69 (63-90) | 84 (82-110) | 8.38 | 0.69 | 21.8 | 22.2 | 21.0 | - | 0.006 / 0.100 | 0.000 / 0.008 | 35 (35-36) | 63/63 |
| ho-mpl | new | 3 | 272 (252-287) / 86.2 | 121 (102-127) | 121 (108-128) | 6.45 | 0.37 | 116.2 (116.2-116.2) | 46.8 | 39.7 | 39.9 | 0.077 / 0.271 | 0.008 / 0.072 | 76 (68-99) | 78/78 |
| ho-mpl | pin | 3 | 327 (327-331) / 87.7 | 109 (99-113) | 116 (112-122) | 5.08 | 0.39 | 117.7 | 50.9 | 43.9 | - | 0.055 / 0.155 | 0.006 / 0.010 | 97 (96-98) | 78/78 |
| ho-mpl | pinAA | 3 | 347 (294-350) / 87.7 | 115 (86-120) | 125 (95-128) | 6.63 | 0.39 | 117.7 (117.7-117.7) | 50.9 | 43.9 | - | 0.051 / 0.153 | 0.006 / 0.010 | 96 (94-98) | 78/78 |
| ho-mplfs | new | 3 | 251 (225-283) / 69.7 | 107 (91-119) | 97 (82-100) | 14.95 | 0.51 | 94.9 | 48.6 | 36.0 | 35.9 | 0.007 / 0.187 | 0.001 / 0.038 | 101 (78-102) | 33/33 |
| ho-mplfs | pin | 3 | 326 (280-362) / 80.9 | 123 (103-129) | 103 (87-143) | 19.57 | 0.67 | 109.6 | 50.5 | 45.4 | - | 0.007 / 0.105 | 0.000 / 0.010 | 95 (94-98) | 33/33 |
| ho-mplfs | pinAA | 3 | 311 (311-320) / 80.9 | 106 (101-106) | 93 (88-97) | 18.56 | 0.67 | 109.6 | 50.5 | 45.4 | - | 0.008 / 0.146 | 0.000 / 0.007 | 98 (98-99) | 33/33 |

Controls, one run each (block objects run on this engine; qcow2 and raw copies are not settled, sampled generations compared)

| workload | arm | n | import CPU ms / MB | commit CPU ms | commit wall ms | wall p95 | map MB | end MB | settled MB | head only MB | compacted | cold p50 / p95 ms | warm p50 / p95 | RSS MB | exact |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| ho-django | blk:4194304 | 1 | 454 / 76.2 | 1833 | 1007 | 83.25 | - | 237.2 | 27.8 | - | - | 0.006 / 0.478 | 0.003 / 0.184 | 55 | 17/17 |
| ho-django | blk:65536 | 1 | 568 / 75.6 | 981 | 1565 | 136.31 | - | 187.9 | 31.7 | - | - | 0.054 / 0.178 | 0.002 / 0.066 | 39 | 17/17 |
| ho-entropy | blk:4194304 | 1 | 0 / 0.0 | 24181 | 13237 | 696.48 | - | 1409.3 | 72.4 | - | - | 0.315 / 0.718 | 0.005 / 0.390 | 58 | 21/21 |
| ho-entropy | blk:65536 | 1 | 0 / 0.0 | 2641 | 3838 | 233.58 | - | 335.2 | 43.3 | - | - | 0.095 / 0.249 | 0.003 / 0.092 | 34 | 21/21 |
| ho-mpl | blk:4194304 | 1 | 446 / 86.7 | 9577 | 5159 | 220.11 | - | 722.0 | 194.4 | - | - | 0.234 / 0.523 | 0.010 / 0.221 | 57 | 26/26 |
| ho-mpl | blk:65536 | 1 | 709 / 87.2 | 3157 | 4898 | 238.81 | - | 441.1 | 121.6 | - | - | 0.096 / 0.188 | 0.036 / 0.087 | 37 | 26/26 |
| ho-mplfs | blk:4194304 | 1 | 526 / 81.9 | 1196 | 677 | 122.12 | - | 144.3 | 49.1 | - | - | 0.007 / 0.398 | 0.004 / 0.120 | 54 | 11/11 |
| ho-mplfs | blk:65536 | 1 | 702 / 81.8 | 430 | 663 | 120.50 | - | 129.7 | 55.3 | - | - | 0.004 / 0.262 | 0.001 / 0.052 | 39 | 11/11 |

{"arm": "qcow2", "workload": "ho-django", "gens": 17, "import_wall_ms": 163, "end_alloc": 182927360, "commit_wall_ms_total": 1725, "commit_cpu_ms_total": 840, "commit_wall_ms_p50": 106.31895065307617, "commit_wall_ms_p95": 127.7012825012207, "exact_sampled": {"0": true, "8": true, "16": true}}
{"arm": "rawcp", "workload": "ho-django", "gens": 17, "import_wall_ms": 30, "end_alloc": 1286774784, "commit_wall_ms_total": 1184, "commit_cpu_ms_total": 520, "commit_wall_ms_p50": 71.29073143005371, "commit_wall_ms_p95": 76.80583000183105, "exact_sampled": {"0": true, "8": true, "16": true}}
{"arm": "qcow2", "workload": "ho-mpl", "gens": 26, "import_wall_ms": 142, "end_alloc": 464375808, "commit_wall_ms_total": 6656, "commit_cpu_ms_total": 3070, "commit_wall_ms_p50": 253.72672080993652, "commit_wall_ms_p95": 330.08408546447754, "exact_sampled": {"0": true, "13": true, "25": true}}
{"arm": "rawcp", "workload": "ho-mpl", "gens": 26, "import_wall_ms": 28, "end_alloc": 2233966592, "commit_wall_ms_total": 1864, "commit_cpu_ms_total": 839, "commit_wall_ms_p50": 72.86643981933594, "commit_wall_ms_p95": 79.48708534240723, "exact_sampled": {"0": true, "13": true, "25": true}}
{"arm": "qcow2", "workload": "ho-mplfs", "gens": 11, "import_wall_ms": 121, "end_alloc": 127328256, "commit_wall_ms_total": 574, "commit_cpu_ms_total": 320, "commit_wall_ms_p50": 44.08764839172363, "commit_wall_ms_p95": 89.19858932495117, "exact_sampled": {"0": true, "5": true, "10": true}}
{"arm": "rawcp", "workload": "ho-mplfs", "gens": 11, "import_wall_ms": 30, "end_alloc": 904884224, "commit_wall_ms_total": 867, "commit_cpu_ms_total": 370, "commit_wall_ms_p50": 83.1747055053711, "commit_wall_ms_p95": 92.58055686950684, "exact_sampled": {"0": true, "5": true, "10": true}}
{"arm": "qcow2", "workload": "ho-entropy", "gens": 21, "import_wall_ms": 26, "end_alloc": 326172672, "commit_wall_ms_total": 4429, "commit_cpu_ms_total": 2070, "commit_wall_ms_p50": 222.06854820251465, "commit_wall_ms_p95": 258.26287269592285, "exact_sampled": {"0": true, "10": true, "20": true}}
{"arm": "rawcp", "workload": "ho-entropy", "gens": 21, "import_wall_ms": 1, "end_alloc": 215314432, "commit_wall_ms_total": 1707, "commit_cpu_ms_total": 250, "commit_wall_ms_p50": 52.03866958618164, "commit_wall_ms_p95": 97.68128395080566, "exact_sampled": {"0": true, "10": true, "20": true}}
