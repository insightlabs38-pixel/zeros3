# DF143: append to an object, and group integration

A log or telemetry producer that needs a durable reply per small batch had two choices: one object per batch, or a
rewrite of the whole object. This adds the third: PutObject at `x-amz-write-offset-bytes`, the same operation under
`PUT /_zeros3/v1/append`, which older servers refuse, and `zeros3 append FILE|- s3://bucket/key`. The contract is in
`S3_COMPAT.md` and `docs/ZEROS3_PROTOCOL.md`. It starts from F49's audit patch; no stored format changed.

What differs from F49:

- **Final chunks.** Chunks up to the last content-defined cut are never written again, and equal those of one PUT of the
  same bytes. The open chunk is held as joined pieces (at most 48) and written once when its cut arrives.
- **Retired bases.** F49 kept chunk references that an authoritative body may already have replaced. The append now pins
  and checks the kept chunks, and stores the object whole again when one is gone.
- **Lost replies.** An optional append id is kept in the manifest UUID, so a retry finds the applied append, also after a
  restart. There is no table and no expiry; it works while that append is the object's latest change.
- **Capability.** Discovery announces appends; the client sends nothing to a server that does not.

Held-out result (inputs and rules fixed before fetching, `code/HOLDOUT.md`; three interleaved rounds, medians; four 2 MiB
streams; every table in `raw/holdout.md`):

| records per append | | object per batch | F49 | simplest append | DF143 |
|---|---|---|---|---|---|
| 1 | written to disk / settled MB | 421 / 33.1 | 866 / 8.66 | 11930 / 8.68 | **517 / 8.66** |
| 16 | | 33.5 / 3.79 | 72.5 / 1.80 | 754 / 1.80 | **53.1 / 1.80** |
| 256 | | 10.1 / 1.25 | 28.6 / 1.09 | 55.2 / 1.08 | **16.0 / 1.09** |
| mixed | | 19.9 / 2.23 | 41.9 / 1.38 | 346 / 1.38 | **32.7 / 1.39** |

- Against F49, 22 to 44% less is written, for the same settled size. The simplest form rewrites the open chunk each time.
- One object per batch still writes the least while ingesting, 19 to 39% less than DF143. What the append saves is the
  result: 13 to 74% less settled, and a restore with 4 requests instead of 406 to 103427 (at batch 1, 0.05 s, not 24 s).
- Acknowledgement and CPU: no difference from F49 that the A/A spread does not cover. Batches of 256 cost about 0.3 s of
  CPU instead of 0.17 s for ordinary objects, and ordinary PUTs are unchanged between the pin and this engine.
- At one record per append the journal is 7.6 of the 8.66 settled MB: about 75 permanent bytes per commit, which this
  does not change. Payload and manifests settle to 1.0 MB.

Limits:

- Each append writes the whole manifest, 36 bytes per chunk. With 1000-byte appends it logs 4 KB per append at 1 MiB,
  22 KB at 32 MiB and 303 KB at 512 MiB (development measurement, in process). Roll objects at 8 to 32 MiB.
- The first append after a restart reads the object once: about 0.1 s at 32 MiB and 1.3 s at 512 MiB.
- An append keeps no history version; snapshots keep prefixes. This is not S3 versioning, and only the listed part of the
  S3 Express contract is implemented.
- A server without the feature takes the S3 header for a plain PUT and replaces the object (`raw/compat.txt` shows it for
  the pin). Clients that cannot check discovery should use the native path.
- Timing is from one virtual machine. Crash cases are process kills, not power loss.

Checks: `raw/tests.txt` (32 named tests in both storage modes, four under the race detector), `raw/compat.txt` (old and
new engine on one store, in both directions).

## Integration of DF140, DF141 and DF142

All three were READY on the common pin 8c894147 with released leases; the merged heads are 53daaaab, aad13001 and 1beb62bf.
Each keeps its own report. No contribution was dropped. What the combination needed:

- **Handoff and protection.** DF142 refused every store with a `PROTECT.json`. Sets beside the store now move with it and stay
  current at the destination. Sets in `-domain` directories know one directory as their writer, so such a store is still
  refused; the message gives the steps (`protect init -adopt` at the destination), and the tested result re-encodes nothing.
- **Handoff and volumes.** Volume roots are listed as state a move carries: every generation keeps its commitment and bytes.
- **Handoff and new writers.** Appends (both paths), volume writers and `protect` are refused on a sealed or handed-off source.
  An append retried at the destination under its id is still recognised.
- **Protection and new roots.** Set retirement counts volume nodes as live. With every pack and one of three domains gone,
  `protect repair` brings back a volume level by level, and an appended object with a snapshot of its prefix. The volume
  roots are outside the sets; `protect status` counts them there and the documentation says so.
- **Appends beside volumes.** Both share chunks under online gc and repack without loss, and an exported volume takes appends.

`zeros3_df143_group_test.go` holds these seven cases (`raw/integration.txt`: with all tests of the group, both storage modes,
three under the race detector). One DF142 test changed: its unknown-state case now uses a file no feature owns, and an
unreadable `PROTECT.json` is a second case. Maps and the producer stamp come from the combined source; no producer sum changed.

## Gates

Tested source: commit 69051abf, engine blob 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a; the commit after it holds only this
report. Receipts: `raw/gate.txt`.

- `scripts/validate.sh fast` **refused its first start** and ran no test: 362 of 3022 tests had no recorded cost, over the
  runner's 10% limit. The pin was at 290 of 2950 and this group adds 72 tests. The measured costs of 61 of those 72 were added
  with the runner's `-add-costs`; no existing entry, threshold or strictness changed, and since none of the 61 costs over
  1 s, fast still selects all 72. 301 tests remain without a cost, so the next group will meet the limit again.
- `fast`, second start: exit 0, 258 s, 2649 selected, 2357 pass, 292 skip, 0 failing.
- `authority`, once: exit 0, 989 s; 2897 selected, 2615 pass, 282 skip, and natively 125 selected, 114 pass, 11 skip; 0 failing
  and 0 unexpected skips in both lanes.
- Not run: race lanes beyond the named tests, root-qualify, qualify.
