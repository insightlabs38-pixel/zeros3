# Held-out inputs and rules (written before any of them was fetched)

- **log**: GH Archive 2024-03-05, hour 10, unpacked, first 512 MiB, in 48 appends with a snapshot after each; then 8 more, then the 8 oldest snapshots go.
- **edits**: CPython source tars 3.12.0 to 3.12.8, unpacked, as versions of one object kept as history; the last 3 as changes, then 3 prunes.
- **tree**: the files of the same nine releases as objects of one bucket, a snapshot after each release; the last 3 as changes, then 3 snapshots go.
- Pin d1a28c22 against the candidate, and the pin again (A/A), 3 rounds in rotating order, one process at a time. A phase's number is its sum over the steps, the median of rounds.
- Every run ends with the graph's live set equal to an expanded full scan, a clean verify, and a gc.

Accepted if: exact everywhere; CPU of changes and of retirements at most 0.7 of the pin on log and tree and not above the A/A range on edits; rebuild, verify
and gc not above the A/A range by more than 10%; resident heap at most 10% above.
