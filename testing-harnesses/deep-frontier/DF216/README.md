# DF216: grouped reads, one read of each stored byte for all consumers of a checkpoint

Contributor slot 1 to DF219, which integrates and runs the gates. Pin research/next 3d9d7c5f (DF212-DF215, engine 57fb5ab3). MB = 10^6 bytes.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5, PyTorch 2.16 (CPU), safetensors 0.8, loopback. Used: DF162, 178, 179, 198, 205 and the source; PyTorch DCP's
planner and StorageReader, the Safetensors header format, AITURBO (FAST '26) for joint plans over consumers and its limits on CPU hosts, Seneca for
bounded stage caches. perf-book was not consulted. **No GPU or fabric is claimed: the gain here is server work, not bytes on the wire.**

## What was missing (cost map on the pin)
- Every consumer asks `/_zeros3/v1/checkpoint` for its boxes alone, and the server reads and proves each stored chunk once per consumer.
  **SHA-256 of chunks is 76% of the server's CPU** of such a load (raw/pin-profile.txt), sending 10%, copies 8%.
- So the work grows with the consumers: 4 replicas of 2 ranks of a 265 MB state cost 6.2 server CPU s against 1.6 for one; ranks of a new topology
  read 1.3-1.5 times the state (stored rows hold several new ranks' columns). Ranks of a layout woven over another (DF162) read 1.8 times even alone.
- The verified chunk cache (32 MiB, a chunk enters at its second sighting) cannot hold a state; a larger store-wide cache would keep what no
  plan needs. Nothing knew that the requests belong together.

## What was built (zeros3.go 16zi2; ARCHITECTURE "Woven extents and checkpoint groups", OPERATIONS and PROTOCOL "Groups")
1. **A group is one plan for all consumers** of one generation: their boxes, the ranges of stored files these read, joined where they overlap into read
   units of at most 4 MiB. A unit is read and proved once through the ordinary reader; units of files that weave the same chunks are read in one pass.
2. **Each consumer gets exactly its own file**, the Safetensors file its boxes give alone, in order, by its own `GET ?group=ID&consumer=NAME`, with a range
   after an interruption. Generation and commitment are in the headers. Nothing is stored: no format, feature, root or journal record.
3. **Bounded dataflow.** Units are read ahead in order of first need (priority, then place), 32 MiB before a consumer, within the group's buffer (default
   128 MiB; 1 GiB and 32 groups per server). A unit goes when its last piece is copied. When the buffer is full the unit used furthest ahead is let go and
   read again by whoever needs it: a slow consumer costs reads, not the others' time. Waiting consumers are served first, by priority.
4. Consumers that go away or never come give up their share after the wait (default 30 s); one that is cut keeps it until then. The group holds its
   generation (`tree retain` keeps it, deletion is refused), ends after the wait unused or by `DELETE`, and is the owner's at an owner's address.
5. `zeros3 checkpoint group -group FILE [-out DIR] TREE` (offline in one pass, or from a server), `checkpoint fetch -group ID -consumer NAME`,
   `CheckpointReader.WriteGroup`; discovery `checkpoint_groups` 1. PyTorch DCP: the coordinator makes the group in `prepare_global_plan` (code/dcp_job.py).

Alternatives: independent requests (the pin, kept as control); the store's cache (above); one multiplexed stream that sends replicas' bytes once (not
built: only consumers on one host gain, IDEAS); a plan of every chunk with counts (units over the ordinary reader give the same reads, and woven batches the rest).

## Held out (code/HOLDOUT.md, committed at 78bd0d43 before the fetch; medians of 3 interleaved rounds, a fresh server each)
H1: Qwen2.5-0.5B, embeddings and 12 layers, bf16, 630 MB, DCP on 2 ranks. H2: pythia-70m after 2 AdamW steps, fp32 with moments, 845 MB, DCP on 2 x 2.
Server CPU s, independent (cand) to group; pin-indep is 0.89-1.08 of cand-indep (the A/A: same path, other build).

| state, consumers | server CPU s | wall s | read MB | peak RSS MB |
|---|---|---|---|---|
| H1, 2 replicas of 2 ranks | 6.41 -> **3.89** (0.61) | 2.94 -> 2.37 | 1315 -> 662 | 404 -> 367 |
| H1, 4 replicas of 2 | 12.80 -> **4.67** (0.36) | 5.94 -> 4.10 | 2619 -> 662 | 650 -> 431 |
| H1, 4 ranks from 2 | 4.27 -> 3.80 (0.89) | 1.80 -> 1.71 | 792 -> 662 | 445 -> 215 |
| H2, 2 replicas of 4 | 9.57 -> **4.90** (0.51) | 4.38 -> 3.16 | 1754 -> 784 | 626 -> 620 |
| H2, 8 ranks from 4 | 6.09 -> 4.46 (0.73) | 2.60 -> 2.10 | 1085 -> 794 | 535 -> 317 |
| H2, generation 1 after 2, 8 ranks | 5.70 -> 4.12 (0.72) | 2.47 -> 1.97 | 1060 -> 762 | 525 -> 344 |
| controls: one, same ranks, 4 stages | 0.98-1.13 | 0.94-1.16 | equal | -71 to +128 |
| H1 woven (one file, then 2 ranks): one, 2, 4 ranks | 0.94, 1.00, **0.67** | 1.11, 0.94, 0.75 | 806 -> 684 | |

PyTorch's own `dcp.load` on H2, 4 processes (2 rounds): 2.43 / 2.20 s -> **2.10 / 1.88**, server CPU 5.2 / 5.1 -> 4.7 / 4.0; 2 replicas of 2: 3.58 / 3.34 -> **2.77 / 2.83**,
server CPU 8.3 / 7.6 -> 5.1 / 5.2. Bytes on loopback equal in both readers; every shard equal in every bit. With replicas or new ranks, the last consumer's
first byte comes 0.08-0.16 s after the start instead of 0.19-0.51.
- **Slow consumer** (H2, 4 replicas of 2, one at 50 MB/s): the others' median last byte 5.06 / 5.03 / 4.91 s against 5.05 / 5.27 / 5.40 without it; held at
  most 142 MB (buffer 134); it read 241-280 MB again, server CPU 6.7-7.1 instead of 5.4-5.6.
- **Cut consumer** (H2, cut at 20 MB of 211, resumed with a range): exact. Frozen engine: 222-279 MB read again, more than its share (191). Final engine (it
  keeps its share while away; post hoc, raw/confirm-cut.jsonl): **48 and 103 MB**.

**Expectations.** Met: 2, 4, 6; 1 for 4 replicas and H2 (0.36, 0.51) and memory, **missed for H1 with 2 replicas (0.61, bound 0.6)**. **3 missed twice**: 4 stages of H1 took
1.16 of the wall (the largest stage gets a quarter of the readers while the others run; priority to it gives 1.94 against 1.96 s, post hoc raw/posthoc-prio.jsonl),
and one consumer of H2 1.13 of the CPU: an extra copy, gone on the final engine (pieces that lie in one unit are written from it: 1.08, raw/confirm.jsonl).
**5 missed** (fixed post hoc, above). **7 missed**: a woven tree of 2 ranks gains 0.94-1.0 (bound 0.85); only 21% of H1 is woven.

## Development (random states, raw/dev-*.jsonl): 265 MB, DCP on 4 ranks
4 replicas of 2: server CPU 6.10 -> 2.33, wall 2.73 -> 1.84; 8 ranks from 4: 2.09 -> 1.78; woven tree, 8 ranks: 3.15 -> 1.48, one consumer 1.87 -> 1.50. Controls equal.

## Proof
- Every consumer of every lab run was compared with PyTorch's own slices of the source state (lab.py `check`), and every DCP shard bit by bit.
- `TestDF216Groups`: random consumers (replicas, parts, matches, priorities) over plain and woven layouts and budgets from 1 byte to 1 GiB: each file equals
  `WriteSafetensors` of its boxes; `Read = Planned + Reread`; replicas read once. `FuzzDF216Plan` (4153 runs) the same. `TestDF216Slow`: a consumer that
  writes nothing until all others have finished does not stop them; one that fails gives up; held within budget plus pieces in use.
- `TestDF216Session`: over the wire, an older generation held against deletion, a cut and resumed consumer, refusals, the group's end. `TestDF216Owners`,
  `TestDF216Commands`, `TestDF216Race`; race detector clean. Receipts: raw/tests.txt.

## Costs and limits
- No bytes on the wire are saved: each consumer receives its own. Replicas on one host could share a stream (IDEAS).
- A lone consumer holds up to 32 MiB ahead and costs up to 8% more CPU; RSS 50-130 MB above an independent request. Order follows bytes of output,
  so the largest consumer finishes last unless it is given priority. Groups live in memory only, and a restart ends them.
- Ranges are joined only where they overlap; neighbouring tensors are separate reads, and a chunk on their border is proved twice. One VM, up to 8 consumers and 0.85 GB.

## For DF219
- Taken: section 16zi2; `POST /_zeros3/v1/checkpoint?...&group=1`, `GET|DELETE ?group=ID[&consumer=NAME]`, error `NoSuchGroup`, discovery `checkpoint_groups`;
  `DELETE` of the checkpoint path in ownerOps; commands `checkpoint group|fetch`, flags `-group`, `-consumer`. `ckHead` is the Safetensors header that
  `WriteSafetensors` now uses. No store feature, root version, journal record or stored state.
- For a consumer capsule: `CheckpointReader.WriteGroup(consumers, budget, writers)` in a process; `openCheckpointGroup`, `fetchCheckpointConsumer`,
  `describeCheckpointGroup`, `fetchConsumer` as client; `Store.ckGroupOpen`/`ckGroupEnd` hold and release the generation. A group is not a durable hold: keep a
  capsule's generations with a view (DF205) or retention, and use a group for the load.
- Not regenerated: rgProducerSource (TestDF45ProducerIdentity, UpgradeKeepsProducerKinds and ProducerChangeInvalidates fail until then; producer digests are
  the pin's), source map lines (srcmap.py has the row), test costs (raw/tests.txt).
