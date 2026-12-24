| arm | rounds | app steps: wall s / CPU s / MB added | fork | dense | whole read s | settled MB | exact |
|---|---|---|---|---|---|---|---|
| pin-write | 2 | 34.7 / 39.0 / 21.2 | 13.4 / 15.0 / 4.8 | 15.6 / 17.8 / 55.2 | 4.226 | 322 | True |
| cand-raw | 2 | 14.9 / 13.3 / 21.7 | 5.6 / 4.9 / 4.5 | 6.2 / 5.7 / 53.9 | 4.249 | 322 | True |
| cand-ovl | 2 | 0.4 / 0.5 / 22.8 | 0.1 / 0.2 / 5.3 | 1.8 / 3.1 / 60.3 | 4.183 | 324 | True |
| pin-aa | 2 | 36.5 / 41.2 / 21.2 | 13.9 / 15.6 / 4.8 | 17.2 / 18.9 / 55.2 | 3.996 | 322 | True |
| pin-new | 1 | 10.4 / 15.3 / 25.8 | 3.9 / 5.9 / 5.9 | 4.9 / 6.8 / 133.1 | 4.025 | 345 | True |
conventional: raw copies 10607 MB, qcow2 chain 1496 MB (overlays 804.7 MB)
per step MB added (round 1):
  s00 {'pin-write': 573.87, 'cand-raw': 573.87, 'cand-ovl': 573.87, 'pin-aa': 573.87, 'pin-new': 573.87}
  s01 {'pin-write': 0.25, 'cand-raw': 0.13, 'cand-ovl': 0.27, 'pin-aa': 0.25, 'pin-new': 0.39}
  s02 {'pin-write': 7.55, 'cand-raw': 7.72, 'cand-ovl': 7.78, 'pin-aa': 7.55, 'pin-new': 7.97}
  s03 {'pin-write': 0.16, 'cand-raw': 0.44, 'cand-ovl': 0.31, 'pin-aa': 0.16, 'pin-new': 0.46}
  s04 {'pin-write': 4.17, 'cand-raw': 4.17, 'cand-ovl': 4.42, 'pin-aa': 4.17, 'pin-new': 5.34}
  s05 {'pin-write': 0.22, 'cand-raw': 0.34, 'cand-ovl': 0.36, 'pin-aa': 0.22, 'pin-new': 0.37}
  s06 {'pin-write': 4.6, 'cand-raw': 4.67, 'cand-ovl': 5.12, 'pin-aa': 4.6, 'pin-new': 5.71}
  s07 {'pin-write': 0.26, 'cand-raw': 0.18, 'cand-ovl': 0.4, 'pin-aa': 0.26, 'pin-new': 0.55}
  s08 {'pin-write': 3.96, 'cand-raw': 4.07, 'cand-ovl': 4.2, 'pin-aa': 3.96, 'pin-new': 4.98}
  f01 {'pin-write': 2.16, 'cand-raw': 2.27, 'cand-ovl': 2.33, 'pin-aa': 2.16, 'pin-new': 2.59}
  f02 {'pin-write': 0.2, 'cand-raw': 0.18, 'cand-ovl': 0.34, 'pin-aa': 0.2, 'pin-new': 0.53}
  f03 {'pin-write': 2.42, 'cand-raw': 2.08, 'cand-ovl': 2.59, 'pin-aa': 2.42, 'pin-new': 2.74}
  d01 {'pin-write': 17.89, 'cand-raw': 17.71, 'cand-ovl': 19.56, 'pin-aa': 17.89, 'pin-new': 43.22}
  d02 {'pin-write': 18.71, 'cand-raw': 17.83, 'cand-ovl': 20.86, 'pin-aa': 18.71, 'pin-new': 45.05}
  d03 {'pin-write': 18.57, 'cand-raw': 18.4, 'cand-ovl': 19.93, 'pin-aa': 18.57, 'pin-new': 44.87}
