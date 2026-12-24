# Held-out plan (committed before any of its data was fetched; the engine is the commit that adds this file)

Development used SmolLM2-135M in hf1, hf5, mp4, mp8, dcp:4, dcp:2x2 and the random states of the tests.

States, public and inert Safetensors, whole:
| name | source |
|---|---|
| qwen | Qwen/Qwen2.5-0.5B, bf16 (tied embedding, width 896), cut to layers 0-7, embedding and norm |
| conv | timm/resnet50.a1_in1k, fp32, 4-axis tensors |
| neox, neox2 | EleutherAI/pythia-160m, steps 142000 and 143000 (revisions), fp16: a step apart, everything differs |
| tuned | neox with the last two layers of neox2: a frozen trunk |

Layouts not used before: mp6 (uneven for 896), dcp:3, dcp:4x2, hf4. If a source is not served, the nearest one of its kind is used and named.

1. **Restores** (qwen, conv: generations hf1, mp6, dcp3, dcp4x2 of one tree; neox: 142000, 143000, tuned, all mp6). Arms: the pin, which can only
   `transfer` to a store on the host and `restore` from it, with that store kept (its best case for increments) or not; and this engine. Cases: cold; the layout
   before is on the host; one rank lost; nothing changed; only one host's rank; next step; frozen trunk; cut after half and run again. Measured: bytes received
   (proxy count), bytes written on the host and space at the peak, CPU of both sides, wall time at 0 and through a relay of 1 Gbit/s.
2. **Consumers** (qwen, conv in dcp3): a real job of 4 and of 2x2 processes loads its shards with PyTorch's S3StorageReader, FsspecReader and the box reader.
   Bytes over loopback, wall time, every shard compared. Also Run:ai on hf4.
3. **Storage**: what the pin's only way to serve such files to S3 clients, composing objects, stores for the layouts after the first, against names.

Expected:
- every restored directory and every shard is exact; `verify -deep` clean; no unproven bytes except for one host's rank;
- layout on the host: at most 6% of the state fetched for qwen, 12% for conv (small tensors); nothing changed: at most 4% and 0 bytes written;
- one rank lost: at most 2 times the rank's size fetched, only it written; one host's rank: at most 2 times its size;
- next step: within 3% of a cold restore's bytes, at most 1.3 times its wall time at 1 Gbit/s; frozen trunk: at most 1.15 times the size of what changed plus 3% of the state;
- cold restore: wall time and bytes no worse than the pin's transfer alone; CPU of both sides at most that of transfer and restore;
- a cut restore run again fetches at most 1.1 times what was missing;
- box reader: at most 1.03 times the shards' bytes; the others at least 1.2 times; composing stores at least 10% of qwen for each layout with split columns, names nothing.

## Second set (committed before it was fetched or cut)

The first set, on engine e71387c4, met its bounds but one (a cut restore of conv fetched 1.15 instead of 1.1 times what was missing), and showed 2.7-3.2 CPU s
on the host to rebuild 511 MB from another layout, 3 times the pin's export. After that a proved chunk is written at once to files that will be written anyway,
and hashed once instead of twice. This engine is the commit that adds this text.
- qwen8: Qwen2.5-0.5B layers 8-15, no embedding, no norm; layouts hf1, mp3, dcp:6, dcp:2x3. neox7: EleutherAI/pythia-70m, steps 142000 and 143000 and the mix with
  the last layer of 143000; mp3.
- Expected: every directory exact; another layout on the host: at most 6% fetched, host CPU at most 2 times the pin's export; nothing changed: at most 4% fetched and 0
  written; next step: at most 1.15 times the wall time of a cold restore; cold: CPU of both sides at most that of the pin.
