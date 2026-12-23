# Holdout, fixed before any of it was fetched

Node cut (48, 16..256 rows), fold 4, the 512/64 row thresholds, window and cache sizes were chosen on GH Archive
2016-05-10 13-15 h and the go1.26.4/1.26.5/1.27.4 linux-amd64 trees. The measured engine is run once on:

- appended log: GH Archive 2019-03-06, hours 9, 10, 11, decompressed and concatenated;
- edited file: scipy 1.14.0, 1.14.1, 1.15.0 source distributions (PyPI), gunzipped tars, written in that order to one key.

Same program (`code/lab_test.go.txt`), same sizes and counts as the development run. No constant changes after it.
