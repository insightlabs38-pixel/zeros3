# F24 failure model

Scope: zeros3 at a43758fb, one serving owner per store, local filesystem plus an optional S3-compatible
repository (managed registry, backups). TRANSITIONS.tsv lists each durable transition with its barriers,
accepted states and refusal paths; this file states the model the lanes test against.

## Contract under test

1. An acknowledged mutation (2xx on signed HTTP, rc 0 on a CLI that reports success) stays visible with exact
   bytes until a later acknowledged mutation or a documented retention rule removes it.
2. A refused mutation (4xx/5xx, rc != 0) is never visible. A mutation without a response (cut process, lost
   reply) may be either, but never half (no wrong bytes, no torn object).
3. Bytes reachable from a current object, a retained version, a snapshot or a registered remote root are never
   deleted, locally or remotely.
4. Damage that cannot be repaired from a verified copy is refused explicitly (non-zero exit or an error
   status naming the problem), never served as data and never reported clean.
5. Lost availability (refusal to open, 503/507, process exit) is acceptable only when it is explicit; it is
   counted separately from 1-4.

The oracle is outside the engine: `code/f24c` records every signed request and its response in a ledger
(acknowledged, refused, unknown) with SHA-256 of each body, and the check compares current objects, ranges and
version history against the ledger; `verify -deep` must be clean after recovery. The engine's own index is
never the oracle.

## Fault classes and how they were produced

| class | mechanism | label |
|---|---|---|
| process kill at a syscall boundary | `code/f24cut` ptraces every thread, counts matching syscalls (write, fsync, rename, unlink, socket write ...) in one global order and SIGKILLs the process at the k-th; every matching call is logged, so each row records the boundary it reached | real process kill |
| failed syscall | f24cut skips the k-th matching call and returns -EIO or -ENOSPC | injected errno |
| power loss | serve runs under strace and is SIGKILLed at a random moment; per append-only file the size made durable by its last completed fsync is derived. Image A loses every unsynced journal and segment byte and keeps the watermark's last fsynced content; B as A plus half of the first unsynced journal frame (torn); C as A with the watermark at its newest content. Each image opens under a fake new boot id, then the operator salvage path if refused; renames into live names are audited for a directory fsync before the next journal fsync | conservative model of permitted persistence subsets; real power loss NOT RUN |
| disk full | private 64 MiB/256 MiB tmpfs in a private mount namespace (`unshare -m`) | real ENOSPC on a scratch filesystem |
| descriptor and memory limits | `prlimit --nofile`, `--as` on the server child; `GOMEMLIMIT` | real limits on one child; cgroup memory NOT RUN |
| remote faults | `code/f24net` proxy between engine and a loopback S3 backend: status:N, drop, drop-after, truncate:N, bad or ignored range, missing object, corrupt body, lost response | controlled local endpoint; real provider NOT RUN |
| on-disk damage | byte flips, truncation, removal of journal frames, watermark slots, sealed segments, descriptors, checkpoint, chunks, registry, root manifests | deliberate damage on disposable copies |
| mutants | five guard removals built in disposable worktrees (patches/mutants/) | scratch only |

## Where the model is weakest

- Compound damage without an independent anchor: if both watermark slots are destroyed and the journal is
  also cut exactly at a frame boundary, nothing local distinguishes the shorter journal from a complete one.
  Each fault alone is handled (wm-garbage opens a clean journal; cut-boundary with a valid watermark refuses);
  the compound case was not run and is an idea, not a finding (IDEAS F24-I006).
- Scheduled maintenance audits physical integrity over up to 8 passes and only after a mutation, so a cached
  live set is never proof that current bytes are intact (F24-009).
- Memory for a full mark or verify grows with object count; a process limit below the peak kills the server
  (F24-002). Recovery is honest (nothing acknowledged lost) but availability is not bounded.
- Version-addressed requests break contract 3 on the baseline (F24-001).
- Not modelled: replication, real media/controller caches, provider consistency, cgroup memory, slow clients.
