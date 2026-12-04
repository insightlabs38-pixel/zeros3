# DF38 method

Question: can a store with offloaded packs be backed up, and can its remote collection stay safe for those
backups, with a native mechanism and no external service? The F8 E2 case is the falsifier: a backup is taken,
the original deletes, prunes, runs gc and collects, and the backup must still restore exactly.

Order (prompt phases A-E). Phase A reproduced F8-002/F18-006/F19-011 on the DF37 binary and listed every remote
DELETE path (LEDGER). DESIGN.md and FROZEN.md were written and pushed (c2b47cab) before any confirmation lane
opened. FROZEN.md was not edited after that.

Oracles are independent of the engine's own claims:
- F8 lanes use F8's harness (a real `zeros3 serve` as the disposable S3 remote, curl SigV4 reads, a SHA-256
  oracle file written when the objects were PUT). Reads come from a fresh process with the remote disk cache
  absent, and `verify -deep` must report OK.
- Go tests use the in-process DF22 remote (a second ZeroS3 store over signed HTTP). They compare remote listings
  before and after every refused collect, and every read is byte-exact against the bodies that were PUT.
- Economics counts requests and bytes at the wire, through a proxy in front of the remote, not with engine
  counters.
- Crash tables use the engine's test hooks: panic at each transition, then rerun with the same inputs.
  Subprocess kills were not used (IDEAS).

Credentials: every command runs with `env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY`. The only remote
credentials are the disposable local pairs of the F8 harness and newDF22Remote. There are no real buckets and
no paid infrastructure.

Mutants (C12) are applied to a copy of the package, one at a time; the whole `TestDF38` suite then runs against
each (code/mutants.py). Fuzzing (C11): four targets with 60 s each, 2 workers. The digest-protected inputs are
also fuzzed resealed, so the structural checks behind the digest are reached.

Out of scope, by design: an adversary with write access to the bucket (it can delete objects directly), and
endpoints without conditional writes (`-init` refuses them).
