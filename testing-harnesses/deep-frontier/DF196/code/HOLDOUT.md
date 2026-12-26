# Held-out comparison, written before any held-out byte was fetched

Question: what does a client get that keeps every release of a file set, and what does it cost against (a) the pin with versions kept by the client,
and (b) the pin without any?

- Development: `flask` from PyPI, sdists 2.2.0 to 3.0.3. Held out: `Django` sdists 5.1 to 5.1.8, and `date-fns` from npm, 3.0.0 to 3.6.0
  (npm "latest" minor of each). All files of a release at the same keys; changed files are PUT, files that went are DELETEd.
- Driver: code/lab.go, AWS SDK for Go v2, 16 workers, one process per server; the oracle is the files on disk (SHA-256 of every byte read).
- Arms, interleaved, three rounds, new store each time:
  - `keys/pin`: the client keeps versions itself, as keys: PUT to the key, CopyObject to `.v/KEY/RELEASE`; for a delete a DELETE and an empty `.v/KEY/RELEASE.gone`.
  - `versions/new`: PutBucketVersioning; PUT and DELETE.
  - `plain/pin`, `plain/new`, and `plain/pin` a second time (A/A): the same PUTs and DELETEs in an ordinary bucket.
- After the load: read one old release whole (4 KiB to 1 MB objects as they are), list all versions, undelete the files the last release removed, roll the whole set back to an old release,
  drop all but the newest three versions of every key, restart.

Expected of `versions/new` against `keys/pin`: load wall and server CPU at most 0.75; requests 0.5; bytes written at most 0.75; retained namespace and manifests after settling
no larger; reading an old release within 5% per object; everything read equals the oracle. Of `plain/new` against `plain/pin`: within the A/A spread, 5% on CPU.
A miss is reported as one.
