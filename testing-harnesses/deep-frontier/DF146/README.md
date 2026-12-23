# DF146: durable operation receipts

A producer whose reply is lost cannot tell a write that ran from one that did not. Sent again, an ordinary PUT replaces what
somebody else wrote since, a DELETE removes it, and a conditional write fails on its own first attempt. DF143 solved this for an
append while it is the object's latest change. This closes the rest: a client names a mutation with a UUIDv7
(`x-zeros3-operation-id`, or `operation_id` in a native commit), and the same request sent again within 24 hours returns the first
result and changes nothing, although the object was since overwritten, appended to or deleted, and the server killed, restarted,
moved or maintained. The contract is in `docs/ZEROS3_PROTOCOL.md` ("Operation receipts").

**Mechanism.** Every mutation already mints a UUID that its journal frame makes durable. With an ID, 62 bits of that UUID are a digest
of store, key and ID, and 12 bits mark it. The receipt is thus published by the mutation's own commit: no record, no write, no
fsync, no format change, no expiry job; older builds read and maintain the store. It expires with the version that holds it, and
prune keeps such versions for 24 h 15 min. Superseded append bases keep no version; their receipts are found in the journal tail
(at most 64 MiB, read once after a restart, on demand). Past the window an unknown ID is refused: "cannot tell", never a second run.

| Workflow | Receipt | How it is used |
|---|---|---|
| PUT, append, copy, complete, delete by a client that can keep an ID | needed | header; `zeros3 operation new`, `operation status` |
| `sync`, `replicate`, `restore`, `append` | needed: a lost reply was "outcome unknown" | automatic when the server announces it; `-operation-id` survives the client's restart (single files) |
| `snapshot create` | the snapshot is its own | create by ID (audit patch 080, transplanted); I added the 24 h limit, so a late retry revives no deleted snapshot |
| namespace batches, authority import, chunk upload, negotiate | have one (batch token, content identity) | unchanged |
| UploadPart, multipart create/abort, bulk delete, buckets, maintenance | repeatable, or no single root to carry one | an ID is refused with 501 |

**Held-out results** (rules fixed before fetching, `code/HOLDOUT.md`; three real streams, up to 2000 batches each, five interleaved
rounds, second set; medians at 1 record per batch; all in `raw/holdout.md`). "Receipt object" is the portable S3 recipe:

| | no ID (A / A / pin) | operation ID | receipt object |
|---|---|---|---|
| append: written MB, journal bytes per ack | 26.6 / 26.6 / 26.6, 117.5 | **26.7, 117.5** | 46.1, 261.5 |
| append: ack p50 ms, server CPU ms | 0.72 / 0.68 / 0.70, 1660 / 1580 / 1580 | **0.75, 1760** | 1.29, 2980 |
| object per batch: written MB, ack p50 ms | 21.2 / 21.2 / 21.1, 0.60 / 0.68 / 0.59 | **21.2, 0.63** | 40.6, 1.25 |

- Every request was sent again after a restart: 179,730 of 179,730 replayed in the second set, 0 bytes written, 0.2 to 0.3 ms each,
  objects exact, deep verification clean.
- An ID costs 3 to 5% server CPU (paired medians; single rounds scatter from -9 to +16%, A/A from -12 to +21%). DF143's append ID
  costs the same. Ordinary requests do not differ from the pin.
- **Negative, fixed.** The first set failed my CPU rule: overwriting one object with IDs cost 78% more CPU, because a new ID read every
  version of the key. A derived index makes that 1 to 2 µs at 10,000 versions; the second set confirms +5%, inside the spread.
- Lookup after a restart (`raw/lookup.txt`): 20,000 superseded appends, a 4.4 MB journal, once. 64 MiB would take about 0.8 s
  (extrapolated, not measured).

**Rejected.** A ring of recent IDs in each manifest rewrites its bytes with every append and dies with the object. A receipt record or
object per operation doubles the commits (measured above). Producer sessions with acknowledged watermarks (RIFL) need a new
persistent format and session recovery, for a saving of nothing here. "Atlas" P1/P2/R1/R8 is cited by audit STATE files, but is in no branch.

**Limits.** Not exactly-once: bounded to 24 h, one key, one store; bundles, snapshots and replication carry no receipts. A plain S3 PUT
has no new guarantee, and a server without the feature ignores the header, so clients check discovery. Grouped journals (lab feature) answer
"unknown" after a restart, once an append replaced a receipt. A build without receipts that appends within the window can hide one:
do not alternate builds. Clock jumps beyond 15 minutes break the window. Overwritten versions are pinned for the window against
aggressive prune. Crash cases are process kills, not power loss; timings are from one 4-CPU virtual machine.

**Checks.** `raw/tests.txt`: 112 named tests (15 new) in normal and retire-all mode, 20 under the race detector. Ten deliberate defects are each
caught; two first survived, and the tests were corrected. `raw/compat.txt`: pin and new engine on one store, both ways. No blanket suite,
`fast` or `authority` was run: that is DF147's.

**For DF147.**
- DF144: a journal rewrite must keep `ManifestUUID` and `VersionID` of roots and rows, and either the last 24 h 15 min of frames (or 64 MiB)
  or a raised `superseded.floor`; then answers become "unavailable", never duplicates. DF145: manifest UUIDs must survive any manifest change.
- After merging run `go generate ./...`, then `ZEROS3_PRODUCER_UPDATE=1 go test -run TestDF45ProducerIdentity .` (no producer sum changed here).
- The pin already has 301 tests without a recorded cost, near the runner's 10% limit: add the 15 of `raw/tests.txt` with `-add-costs`.
- One DF143 test changed: its flaky server can hide operation support, so that the append-ID path stays covered.

Literature: Liskov, Shrira and Wroclawski (at-most-once with synchronized clocks) for the window; RIFL for receipts published with the effect;
S3 RenameObject's client token for the mismatch error; Cloudflare R2's write-ID recipe as the object-metadata alternative.
