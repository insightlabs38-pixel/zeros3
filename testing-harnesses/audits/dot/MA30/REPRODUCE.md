# Reproduce MA30

Use Linux amd64, Go 1.27.0 and Python 3 with sqlite3. Prepare a clean native root test package at DF33 0905867a182544959692acbef8fc6bce9179aab8 and copy its zeros3.go into fresh scratch with code/ contents. Reuse LR19's fixed generated and packed wide TAR fixture; do not use a production store. The engine SHA-256 before experiments is f1fcbb9ccdbb77b76fe5268f005cdfe966f730c2aa1a88945c21fa6c9f5bf805.

    bash run-native.sh /path/to/DF33-root-tests /path/to/LR19-native-fixtures/wide
    bash qualify.sh /path/to/DF33-root-tests /path/to/LR19-native-fixtures/wide
    bash followup.sh /path/to/DF33-root-tests /path/to/LR19-native-fixtures/wide
    bash whole-confirm.sh /path/to/LR19-native-fixtures/wide
    python3 summarize.py > raw/metrics.tsv
    python3 summarize.py follow > raw/follow-metrics.tsv
    python3 summarize.py whole > raw/whole-metrics.tsv

The first runner builds a real SQLite database (including integrity_check) and compacts its four non-TAR objects once. Stock regression on a differing explicit length is deliberately checked separately from tests that should pass. Broad qualification includes signed tests, healthy CAR-range fuzzing, race, vet, and standalone build. The follow-up verifies virtual reader alias lifetime, extra CARv2/SQLite boundary ranges and exact code against the same physical fixtures. Qualification command may require a short wait for the Go compiler or local disk cache; no remote service is needed by the backends.

Patches length, buffers, cache, SQLite and CAR subfamilies are independently reusable DF33-base patches. Borrow-stack, initial, without-nav and selective are alternative combined candidates, not cumulative with one another. Cumulative.sh explicitly regenerates selective changes over the older MA29 + LR19 exact candidate and reruns fixed MA28/LR18 fixtures together. No data files or binaries are committed.
