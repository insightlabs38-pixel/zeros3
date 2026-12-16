# LR970: ordered checkpoint deltas compete; exponent conditioning is narrow

Three actual training trajectories, on 27 pinned 256 KiB slices.
SmolLM2 slices are BF16. This OLMo base trajectory and Pythia are F32 (not a float16 recast).
The exact byte and digest comparisons passed in 2,268 frame cases x eight
encodings, plus special bit-pattern controls. The unchanged positions are
sparse: the near OLMo pair has four exact words across the three windows.
The gains are mostly locality rather than directly copying unchanged words.

| Near pair, 16 KiB frames | Independent byte planes | Best codec with independent fallback | Best with cold anchor frames |
|---|---:|---:|---:|
| OLMo | 709,947 B | 493,058 B | 1,203,030 B |
| Pythia | 419,401 B | 340,789 B | 759,968 B |
| SmolLM2 | 611,671 B | 582,760 B | 986,478 B |

At 4 KiB grouping by anchor exponent never improved the split unconditioned
codec on a true near or wide pair (0/18); framing erases the gain.
At 16 KiB the near-pair best costs 6,028 B, 7,289 B and 1,110 B less
with conditioning than without it, beyond the much larger ULP/other
reference delta gains. Disassociated references kept independent coding
in all 27 family/window/role cells. The cold-reads column is a modeled
charge using each sample's actual independently compressed anchor
frames and the same per-frame metadata. Observed near-case anchors would
need modeled hit rates of 57–82%, 79–84%, and 88–98% at 16 KiB to beat
the no-reference fallback. This excludes whole-chain, filesystem, and
request costs; it is not a native latency claim.

No default candidate. Revisit only for a size-dominant archival class
with verified anchor retention, or near-only batches where a shared
authenticated anchor is already resident. A native delta working set
can still differ materially from this framed zlib implementation.
Reproduce: run acquire.py, screen.py, then gate.py with Python 3.12+.
See [the literature comparison and eligibility rules](PLAN.md) and
[complete per-role measurements](samples.json).
