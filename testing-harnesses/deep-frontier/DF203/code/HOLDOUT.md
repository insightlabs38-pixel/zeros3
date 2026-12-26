# Held-out comparison, written before any held-out byte was fetched

Question: what does it cost to let the store carry out "old versions go after 30 days, but two stay; markers without versions go",
against the only way there is on the pin: a client that lists all versions and deletes by ID?

- Development: Django sdists 5.1 to 5.1.8. Held out: SQLAlchemy sdists 2.0.20 to 2.0.35 (16) and botocore sdists 1.34.0 to 1.34.90 in tens (10).
- A store with a real past: code/aged_test.go.txt loads the releases a week apart at the same keys of a bucket with versions (changed files PUT, files that went
  DELETEd) under a clock of its own, the last one yesterday. So the rules meet the ages they are for, and the server runs on the real clock.
- Arms, each on a copy of that store, three rounds, interleaved:
  - `rules`: this build, PutBucketLifecycleConfiguration; done when the status says that nothing is due.
  - `client`: the pin, code/reaper.go (AWS SDK for Go v2): ListObjectVersions by 1000, the same rule from the times it is told, DeleteObjects by 1000. One request at a time.
- Measured: wall, requests, server CPU, bytes the server wrote; then the list of versions of both, which must be the same, `verify -deep`, and the store's size after gc and repack.
- Beside it: latency of a client that PUTs and GETs 4 KiB objects in another bucket (four workers) alone, while the rules are carried out, and while the client reaps.
- Synthetic, in process: 300 000 objects with one retained version each: a pass that finds nothing, and one that removes a tenth.

Expected of `rules` against `client`: the same versions left; server CPU at most 0.5; bytes written at most 1.0; wall not longer, although every commit is followed
by a rest; p99 of the other client at most 1.5 times what it is alone, and no worse than beside the reaper. A pass that finds nothing: under 1 s per million rows.
A miss is reported as one.
