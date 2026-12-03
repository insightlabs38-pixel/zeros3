# F8 · Remote storage, durability and lifecycle (in progress)

Audit of ZeroS3's remote pack tier (`zeros3 remote init|offload|recall|collect|status`,
rebalance offload, stub/sidecar/read-index lifecycle) at the DF26 tested engine `a477f50`.
State: see [STATE.md](STATE.md). Findings: [FINDINGS.tsv](FINDINGS.tsv).

## Early critical finding (published before close)

**F8-001 CRITICAL, CONFIRMED.** `remote collect -apply` permanently deletes the remote body
of a live, acknowledged object when the local stub cannot be read as a stub. Reproduced with
the real binary over real SigV4 HTTP (a second `zeros3 serve` as the bucket), three ways:

| Local condition (one 1.2 MB pack of six) | collect result | after the cause is undone |
|---|---|---|
| stub unreadable (EACCES; any open/read error takes the same branch, e.g. EIO) | sidecar cleared as "pending", object deleted | `k004` unreadable, `verify -deep` FAILED |
| one byte of the stub's 16-byte header damaged | same | same |
| stub present, its `.remote` sidecar missing | object deleted as an orphan | same |

Cause (`zeros3.go` `remoteCollect`, `isRemoteStub`): any error opening or reading the
stub's magic counts as "not a stub"; a non-stub file beside a sidecar is taken as an
unpublished offload, so the sidecar is removed and the object, now unnamed and older than
grace, is deleted in the same pass. Stubs without sidecars are never looked for. The remote
copy was the only copy of the body; before collect it was intact and recoverable.
Reproduce: `ZBIN=<a477f50 binary> W=<scratch> code/e1_collect_failopen.sh eacces|magic|nosidecar`
(as root; the eacces variant runs collect as uid 65534). Default grace is 15 min, so any
object uploaded more than 15 min earlier is deleted without `-grace`.
