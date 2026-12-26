# DF205 held-out comparison, written before any held-out byte was fetched

Question: a consumer needs input from one state of an application (documents in a bucket, a file tree, a disk) on a running server, while all three go on.
What does a view cost against the only complete way on the pin: `capture create`, `capture archive -endpoint`, `capture restore -from`, delete?

- Development: golang.org/x/tools v0.20.0, v0.21.0 (documents), golang.org/x/net v0.24.0, v0.25.0 (tree), golang.org/x/text v0.14.0, v0.15.0 (ext4 image of 1 GiB).
- Held out: k8s.io/apiserver v0.31.0, v0.31.1 (documents), github.com/aws/aws-sdk-go v1.55.0, v1.55.5 (tree), github.com/cockroachdb/pebble v1.1.1, v1.1.2 (ext4 image of 2 GiB, sparse volume).
- Three rounds, arms interleaved, a fresh copy of the loaded store each. Every arm begins at release 1; as soon as its state is fixed, all three heads go to release 2.
  - `few`: 500 ranges of 4 KiB, seeded, a third from each member, each compared with release 1's bytes. A view reads them in 10 requests; the pin has to restore first.
  - `all`: everything as files (`view copy` against archive and restore), every file compared with release 1's.
- Measured: time until the first right bytes, wall, server CPU, bytes the server sent, bytes the server wrote, bytes the client kept on disk; and what stays in the store after the consumer is
  done and gc ran, against a store that had no consumer.
- Beside it, `lat.py`: a client that PUTs and GETs 4 KiB objects, alone, while views are opened and ended without a pause, and while captures are taken.
- `scale.py`, synthetic: 100 000 objects, 20 of them changed, then a view and a capture; a listing of 1000 keys and a GET through a view against the bucket itself.

Expected, view against pin:
1. Every compared byte equal in both arms.
2. `few`: first bytes in at most 0.1 of the time, wall at most 0.1, server CPU at most 0.2, bytes sent at most 0.05, bytes kept on disk 0.
3. `all`: wall at most 0.8, server CPU at most 1.0. Bytes sent are no aim: the archive of the pin is stored uncompressed, as is what a view sends.
4. After the end and gc at most 0.5% more in the store than without a consumer.
5. p99 of the other client beside views at most 1.5 times what it is alone.
6. At 100 000 objects a view opens in at most 0.2 of a capture's time; GET through a view at most 1.3 times the bucket's.
A miss is reported as one.
