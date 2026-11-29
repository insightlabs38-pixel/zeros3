# DF7 preregistration

Starting from DF6 closure `61720e6`. GF5's adaptive bit-pattern residuals
were 8.3% larger than native ZN7 on the Pythia-14M lineage and kept
roughly 2.3 standalone checkpoints after prune. The strongest new
question is whether cross-step predictability remains valuable after
paying for exact low-order fields, independently seekable segments, and
any ancestor carried past retirement.

## Inputs and isolation

[Source pins](sources.tsv) register OLMo-1B step 1000, 2000, 3000 and
10000 for development. The first three provide an evenly spaced
forecast control and the last tests a longer interval. SmolLM2-135M
is a separate training lineage with original BF16 Safetensors
checkpoints, four untouched targets, and a similarly uneven timeline.
Stanford CRFM's GPT-2 small x21 supplies a second independent
confirmation lineage, with FP32 optimizer moments and master weights
from the named rank-0 DeepSpeed shard at four actual training steps.
The published BF16 and FP32 payloads are used at the original dtype.

Read only bounded header and ZIP-directory metadata before selecting the
samples. Record exact original source ranges, shape, dtype, originals'
pinned revisions and upstream LFS digest, and local per-region and
sample-file SHA-256. Materialize only registered selections and preserve
the complete sample manifest. Full source SHA applies to the upstream
file as declared by the host. The byte-range procedure independently
verifies the sampled bytes. Deterministic small Safetensors envelopes
are a common seekable test input. They retain original tensor bytes for
each sample and do not claim original full-checkpoint wire identity.
Register (or independently capture) confirmation SHA before optimizing
on its numeric payload. Use confirmation bytes only after code and
comparison protocols are frozen. Pythia/GF5 may be used for regression.

## Hypotheses and comparisons

- Compare exact integer/modular and XOR residuals, sparse bit/position
  changes, independent float fields and their conditional substreams.
  Measure bit-field differences and entropy separately by original
  tensor, row/channel neighborhood, step interval, and moment type.
  Shuffling the aligned basis probes how much correlation comes from
  training-step continuity rather than broadly similar marginal values.
- Price shape-aligned integer predictors and multi-anchor prediction
  against direct bitplane/FPE, existing native ZN7 and meaningful
  content-agnostic controls. Numeric prediction can nominate a value.
  The recorded correction and verified output must preserve every bit
  including NaN payloads and signed zero. Analyze predictor- and
  dependency-related regressions separately from entropy overhead.
- Use physical records and exact closure for a bounded oracle over small
  histories. Compare direct, nearest, oldest and shared basis policies
  with an exact selection accounting for candidate reads, index,
  physical pack units and step-specific dependencies. Compare visible,
  snapshot-pinned, pruned, and migrated states, including staging
  and carry writes. Use native materialization to check the estimates.
- Compare signed HEAD, sparse tensor ranges and whole reads using
  native verification, exact bytes, cold/warm trace, CPU and transient
  memory. Separate representation costs from any cache/coalescer benefit.
  Preserve cancellation and native resource guards.

Compare with native CDC, native archive and ZN7. If a contender looks
strong on payload, continue until there is an actual native physical or
access comparison. Preserve genuinely distinct negative explanations.
All paths remain opt-in and qualified through focused tests, followed
by closure qualification. Confirm performance on the frozen held-out
lineages under initial and reversed lane orders.

## Prior art

GF5 already evaluated per-window adaptive residuals, field-separated
codes, topology lifting and two-anchor prediction. ZN7 chooses frames
from available anchors and reconstructs exact output by verified block.
XOR temporal predictions and leading/trailing-zero coding appear in
[Gorilla](https://www.vldb.org/pvldb/vol8/p1816-teller.pdf).
Predictor-driven compression and integer correction have close
precedents in [FPC](https://doi.org/10.1109/TC.2008.131).
No general novelty claim follows from these mechanisms. Assess the
conditional field and retained-dependency combinations on authentic
multistep evidence with native access and retirement economics.
