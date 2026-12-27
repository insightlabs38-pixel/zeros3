# DF216 held-out plan (fixed before the data is fetched)

Engine: the candidate as committed with this file. Development used only random states of code/gen_dev.py (raw/dev-*.jsonl).

## Data (fetched after this commit; code/holdout_data.py)
- H1: Qwen/Qwen2.5-0.5B, embeddings and layers 0-11, bf16 as published: a serving load, no optimizer. Saved as DCP on 2 ranks, and
  in a second tree as one Safetensors file followed by DCP on 2 ranks (woven).
- H2: EleutherAI/pythia-70m after AdamW steps 1 and 2 on local text (code/train.py of DF162): fp32 weights and both moments. Saved as
  DCP on a 2 x 2 mesh, generations 1 (step 1) and 2 (step 2).

## Arms, interleaved in random order per round, 3 rounds, a fresh server per run
pin-indep (each consumer its own POST on the pin), cand-indep (the same on the candidate), cand-group (one group, a GET per consumer).
Consumers: one; tp:N on the stored rank count; tp:2N; dp:2xN and dp:4xN (replicas); pp:4. H2 also: group on generation 1 after 2 exists;
a slow consumer (50 MB/s) among dp:4x2; one consumer cut after 20 MB that goes on with a range. PyTorch jobs (code/dcp_job.py): dcp.load
on 4 processes and on 2 replicas of 2, readers boxes and group.

## Expectations (medians)
1. Replicas: server CPU at most 0.6 of cand-indep for dp:2xN and 0.45 for dp:4xN; peak RSS at most 160 MB above cand-indep.
2. tp:2N: server CPU at most 0.95 of cand-indep; bytes read at most 1.05 of the union of the stored ranges.
3. Controls (one, tp:N, pp:4): server CPU and wall at most 1.12 of cand-indep.
4. Slow consumer: the others' median time to their last byte at most 1.2 of the same group without it; peak held at most budget + 64 MiB.
5. The cut consumer's file is exact; the group reads at most its remaining share again.
6. Every consumer's file equals PyTorch's own slices of the source state (lab.py check); every DCP job: wrong 0.
7. Woven tree: server CPU of cand-group at most 0.85 of cand-indep for one and tp:N.
