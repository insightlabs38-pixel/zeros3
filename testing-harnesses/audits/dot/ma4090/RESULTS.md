# MA4090: one model base hop kept less after predecessor retirement

Unchanged prefer-mode store eligibility, ext4, actual three-stage
public OLMo/F32, Pythia/F32 and SmolLM2/BF16 tensor payloads wrapped
with unchanged layout per family. Compare deepest compatible catalog
base with a cap of one residual dependency. With all stages present,
the measured allocated blocks were identical within each pair.

| Family | Deepest retained | One hop retained | Deepest source | One hop source |
|---|---:|---:|---:|---:|
| OLMo | 2,846,720 B | 2,236,416 B | 4,110,582 B | 2,923,359 B |
| Pythia | 1,990,656 B | 1,658,880 B | 2,965,279 B | 2,314,897 B |
| SmolLM2 | 2,560,000 B | 1,998,848 B | 3,829,504 B | 2,700,835 B |

After actual retire/GC/repack, retained blocks fell 16.7–21.9% and
source codec bytes for the same five 4 KiB head reads fell 21.9–29.5%.
Published head tensor depths changed from 3 to 2 (two residual
dependencies to one). All ordinary/race measurements agree and 48
signed current replies per pass match, with independent deep verify.
The synthetic control got the depth change but essentially no footprint
gain, correctly limiting the general claim.

This is prefer-mode structural evidence, not the mixed serving
optimizer and not a physical-device latency result. Before choosing a
production policy, test how a successor is written without an available
shallow base: MA4118 compares shallow preference vs a hard cap on
larger row-aligned checkpoints under interleaved retirement.
