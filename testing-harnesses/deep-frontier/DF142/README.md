# DF142: planned store handoff, one writer process, fenced offload

**Native in `zeros3.go`** (section 13g3, plus small gates in 4d, 5 and 13g). Three ownership changes on pin `8c894147`:

1. **One writer process.** On the pin two processes could open one store for writing (two `serve`, or `restore` beside a
   server). Both answered 200, and the store then refused to open: `code/two_writers.sh` got 80 of 80 PUTs acknowledged and a
   damaged journal. Every writer open now takes the existing segment lock first, and a second process is refused.
2. **Remote offload is fenced** (after F48). It checks the registry before the first upload and before each object's stubs, so
   a superseded owner, or an unmanaged copy of a managed store, keeps its packs and publishes nothing.
3. **`zeros3 handoff prepare | seal | move | cancel | status`** moves a store to a new directory and makes that the writer.
   The commit is one durable write to the source's `HANDOFF.json`. Before it the source owns the store and `cancel` is exact;
   after it the destination does, for good. Feature `handoff1` keeps older builds off the source, and off the staged copy until
   the commit. The operator contract is in `docs/OPERATIONS.md`, "Moving a store to a new directory".

**Proof.** The whole destination is read back before the commit: packs against the digest in their name, other files against
the source. A prepared pack needs 64 bytes from the sealed source. Every one-byte change of both pack forms is caught.

## Measurements (one host, median; wall includes durability; `code/move_bench.py`)

| store, cold cache | cp, no proof | cp + diff -r | cp + verify -deep | DF119 backup + owner restore | move | write pause after prepare |
|---|---:|---:|---:|---:|---:|---:|
| nginx history (held out), 11 MB, n=5 | 0.024 s | 0.039 s | 0.151 s | 0.108 s | 0.054 s | 0.049 s |
| redis history (held out), 24 MB, n=5 | 0.039 s | 0.060 s | 0.300 s | 0.190 s | 0.087 s | 0.068 s |
| synthetic mix (dev), 159 MB, n=3 | 0.179 s | 0.287 s | 0.405 s | 0.642 s | 0.258 s | 0.124 s |
| random 8 MiB objects, 2052 MB, n=2 | 1.845 s | 3.211 s | 4.015 s | 6.394 s | 2.630 s | 0.955 s |

- Move writes one copy and needs no other space; the DF119 path writes two copies. It carries history and uploads, as `cp` does.
- Small stores pay 15 to 30 ms of fixed cost (settle, open, records), so there `cp` + `diff -r` is faster. It has no ownership.
- Live clients (`code/live_bench.py`): at 2 GB a handoff pauses writes for 0.93 s and reads for
  35 ms; stop, `cp`, `diff -r`, start pauses both for 1.99 s. Every acknowledged PUT was in the destination.
- SIGKILL at random times, 180 rounds (`code/kill_loop.py`): never two writers by this build or the pin, and every rerun ended in
  the exact store. An earlier run found a leftover record file that blocked the rerun; it is fixed.
- Offload fence: 1 + N registry GETs of 384 bytes for N objects (33 objects: 66 to 100 GETs, +0.02% bytes); no wall change
  outside A/A spread on loopback. A real link pays one round trip each.

## Limits

- Same-host evidence only: one kernel, local file systems, simulated crashes and SIGKILL. No power loss, no second host, no NFS.
- Stores with a remote are refused. So is any store root entry the build does not know (below).
- No mode for a source that is unreachable: that is a restore, not a handoff.
- The write pause grows with store size, because nothing that was proven earlier is trusted at the commit.
- The offload fence detects a takeover, it is not consensus: one between the last check and the stub is still possible.
- `TestB9CrossProcess` kept a writer open beside a second writing process. Its observer is now a shared reader.

## For DF143

- **New state in the store root** (`volumes`, `PROTECT.json`, append state) makes handoff refuse until its name is added to
  `handoffKnown`. Add it only if a copy of the directory carries all of it. `volumes` looks like it qualifies (check it); add it to the
  `TestDF142MoveExact` fixture. `PROTECT.json` is bound to the inode, and its domains may lie outside the root: keep it refused.
- **New writers** must open with `OpenStore`, or hold `acquireStoreLock(root, true)`. Anything that writes under the shared
  lock or without a store open must call `handoffGate(root, true)`, as `repair` does. HTTP writes stop at `srv.readOnly`,
  which refuses every method but GET and HEAD.
- **Extend `df142Refuses`** with each new command that writes (volume, append, protect apply and repair).
- Any new test in which two processes write one store fails now, by design.
- On merge: regenerate the source map and `rgProducerSource`.

Tests: `code/run_tests.sh` (named lists), receipts in `raw/tests/`. New 14, existing 36 and multi-process 17 pass in
normal mode; 14 and 32 with retire-all; 18 under `-race`. Timings are from engine blob `744780a2`; the final `147e1376` differs only in
where the record is staged. The offload fence was timed on commit `0738596c`, whose offload code is the same.
