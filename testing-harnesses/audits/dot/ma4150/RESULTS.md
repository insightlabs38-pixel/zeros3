# MA4150: small physical records held after real compression

Three pinned 4 MiB F32/BF16 samples, fixed 256KiB logical windows, six conditions per
sample. Ordinary and race agree on each of 72 range measurements, 18 format and
allocation records, 18 codec enrollment records and all signed exact witnesses.
The 262144 label is the production CDC sentinel, not fixed 256KiB output.

| Sample | Compressed total allocated bytes CDC / fixed64 / fixed16 | Compressed scattered source bytes CDC / fixed64 / fixed16 |
|---|---:|---:|
| OLMo F32 | 3,686,400 / 3,608,576 / 3,633,152 | 3,614,332 / 3,587,882 / 898,180 |
| Pythia F32 | 2,105,344 / 1,998,848 / 2,015,232 | 2,402,582 / 1,984,138 / 495,857 |
| OLMo Instruct BF16 | 3,092,480 / 3,002,368 / 3,031,040 | 2,211,785 / 1,491,684 / 420,548 |

Each scatter batch requests 65,536 bytes. Fixed16 reduced counted encoded codec
input 75–81% versus CDC and 72–75% versus fixed64. Compared with fixed64 it cost
only 16–29 KiB of total allocation (including an 8 KiB descriptor-block increase).
The dense batch also used less input than CDC in all three samples but fixed16
was worse than fixed64 by 8.0% on dense Pythia (1.205 vs 1.115 MB). This is
authenticated record source demand, neither physical device I/O nor latency.

Before compression the fixed16 layout occupied more than CDC for all samples.
After explicit pack recode it beat CDC on ext4 for all three. The recovery
charges the real pack movement rather than ignoring descriptor/rounding costs.
Keep 16/64 choices as empirical candidates; no default or multi-version claim.
