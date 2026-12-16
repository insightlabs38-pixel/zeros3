# MA4106: unforced size-eligible real checkpoint history

Three pinned step-aligned ~1.5 MiB Safetensors objects each for Pythia,
OLMo base and SmolLM. Twenty-seven SHA-verified model slices supplied the
unaltered floating-point payloads. All were eligible for native ZN7
without lowering the production size limit. Compare exactly the same
history with CDC, mixed optimizer without ZN7, and normal mixed.
All ext4 totals, selection counts and exact signed current / historical
verified reads matched in ordinary and race.

| Family | CDC bytes | Mixed without ZN7 | Normal mixed | ZN7 offered / stored |
|---|---:|---:|---:|---:|
| Pythia F32 | 4,743,168 | 4,747,264 | 3,653,632 | 2 / 1 |
| OLMo base F32 | 4,743,168 | 4,743,168 | 4,120,576 | 2 / 1 |
| Smol BF16 | 4,734,976 | 4,734,976 | 4,734,976 | 2 / 0 |

Pythia and OLMo save 23.0% and 13.1% of ext4 blocks versus CDC,
respectively, with the full unforced optimizer. Smol does not adopt
either candidate. Pythia without ZN7 is 4,096 B larger than CDC, versus
630,784 B on the distinct, below-threshold MA4104 fixture. This phase
changes both eligibility and the sampled rows; it is not an isolated
threshold experiment. The same-study ZN7-off arm supports a benefit
on these two admitted histories, not a general default or latency
claim. These are compact fixtures, not complete checkpoints.
