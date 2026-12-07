# F22 reconciliation

## Pin and build identity

- Engine: DF48 close `3ab035dd3ea4498716bac3b1bdce51359120dfa5`, `zeros3.go` sha256
  `2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d` (143,324 lines), go.mod `go 1.27.0`.
- Toolchain: the host had Go 1.24.7; the go command auto-downloaded the go1.27.0 toolchain module
  (`golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64`, created 07:43Z) to satisfy go.mod. Every engine
  binary in F22 is built by go1.27.0 (`go version -m`: `mod zeros3 v0.0.0-20261207044523-3ab035dd3ea4`).
- Binaries (not published): `zeros3-df48` sha256 `46eebd34…` (arm A); `zeros3-f22p` = A + P1, digest in
  `raw/holdout/`; harness `iobench` and `barrier` built from `code/` (Go 1.24 module, stdlib only).
- Host: Firecracker VM, 4 vCPU, 15 GiB, kernel 6.18.44, ext4 on virtio `/dev/vda` (mount
  `rw,relatime,discard`, default data=ordered journal), device write cache "write back". `/proc/diskstats`
  is the guest block layer, not the medium: F22 reports it as "block-layer" bytes and never as device
  or NAND amplification.
- Milestone recheck (08:35Z): research/next tip `20204b28`, DF49 still active (no newer closed engine);
  main `2ac9caba` unchanged. DF48 stays the latest qualified pin; nothing below is superseded.

## Earlier findings, as they bear on F22

| Item | Earlier claim | F22 disposition |
|---|---|---|
| F16-005 / F18 D14 | 10.2 KB device writes per 1 KB PUT, one writer (historical pin) | Re-measured on DF48: process `write_bytes` 9.8 KB/PUT agrees, but the guest block layer shows 19.5 KB and 2.0 flushes per PUT. The difference is two ext4 journal commits per PUT (both data files grow), which per-process counters never see (F22-001). Sharing fsyncs across writers already exists: 0.49 flushes and 6.3 KB per PUT at 16 writers. |
| F16-010 / F18 N7 | open re-hashes the journal prefix | Not re-measured at 10^6 objects. Observed on DF48: every CLI open preads all of `visibility.log` (1.09 MB on the maintenance store), and recovery reads and SHA-256s the whole active segment (bounded by 2x the 32 MiB target). Passed to F24 as open/replay cost (F22-009). |
| F16 OT-1 (L2), D1, D3 | unified object table, sealed journal, per-object metadata | Format work owned by DF52. F22 supplies the barrier measurements DF52 needs (BARRIERS.md), not a format. |
| F8-002 (carried by F20/F21) | unprotected backups | Stale on a pre-DF38 pin: DF38 protects managed backups; unmanaged filesystem copies are unprotected by design. Not in F22 scope; not reopened. |
| DF24/DF28 | cache and write accounting | Consistent with F22's process counters; F22 adds the block-layer view and the attribution of the gap. |
| DF31/DF37 | online maintenance, rotation | Present on the pin (maintenance passes in the qualification runs). F22's maintenance lanes run offline commands; online interference is handed to F23 (I/O overlap). |
| DF40 | compact records, sealed journal, lazy fences | Visibility frames measured at 132 B per small PUT, one pwrite + fsync each; the ack watermark is a 512 B pwrite with no fsync (lazy). |
| DF47 | carry verified records, still decode and verify | Repack re-reads its staged pack in full (5.64 MB read for 5.64 MB written) before publication: a deliberate verification read from the page cache, kept. |
| DF48 | fewer repeated manifest reads | Ranged GETs of 4-16 MiB objects still pread the object's inline manifest per request (about 16 KB per range request: 1.4 preads of about 11 KB). Recorded, not pursued (F22-007). |
| DF49 (active) | pack handle cache, snapshot delete by kept roots | Not claimed. On DF48 a small GET opens and closes the segment per request (2,001 opens for 2,000 GETs) and repack opens the source pack per live record (876 opens for 2 packs). Recheck when DF49 closes. |
| DF52 (pending) | framing / format | F22's one-barrier bounds and the P1 measurements are inputs, not a format proposal. |

The Dot audit was not read; nothing here depends on it.

## Cost map at the pin (what an acknowledged mutation physically costs)

- 1 KiB PUT, one writer: segment record 1.45 KB (pwrite + fsync), visibility frame 132 B (pwrite +
  fsync), ack slot 512 B (pwrite, no fsync), one statfs and one failed stat of `chunks/` per request.
  Block layer: 6.4 writes, 19.5 KB, 2.0 flushes. Store growth 1.55 KB.
- 1 KiB PUT, 16 writers: 1.65 writes, 6.3 KB, 0.49 flushes per PUT (group commit, about 4 PUTs per group).
- 64 MiB PUT: staged once to `tmp/` (1.0x write), re-read once from the page cache for verification
  (1.0x rchar), renamed into `packs/`; block bytes 1.004x logical.
- Repack after pruning history: 30 MB read and 5.7 MB written (DEFLATE on rewrite) to reclaim 61.7 MB.
- Ranged GET: whole chunks are read and hashed: 19.5x bytes at 4 KiB ranges, 2.1x at 64 KiB, 1.08x at 1 MiB.

## Ranked hypotheses at the start, and outcome

1. Small-PUT barrier economics (two size-extending fsyncs per group): CONFIRMED as the dominant
   avoidable cost at low concurrency; P1 attacks the size changes, the control bounds a one-barrier design.
2. Per-request open/close and preads on GET: CONFIRMED on DF48; DF49 territory, not claimed.
3. Maintenance staging and copies: measured cheap at this scale; verification re-read is deliberate.
4. statfs per PUT and failed `chunks/` stat per request: measured as syscalls only; no block I/O; negligible.
5. Range-read verification granularity: CONFIRMED structural (chunk-granular hashes); DF52 input.
