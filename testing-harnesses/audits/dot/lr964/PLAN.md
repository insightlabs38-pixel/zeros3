# LR964: independent entropy windows on public tensor holdouts

After LR960's synthetic BF16 result, sample fixed 512 KiB slices
from actual embedding, attention and MLP tensors in three public
models. Pin immutable Safetensors revision, bounded HTTP range,
header digest and SHA-256 for each slice. These are inert byte
samples: do not load models, run inference or publish weights.

Compare actual pack compression, exact exponent-only split,
exponent plus independently Huffman-coded tail, and generic
byte-lane Huffman, with each kind paying the same 41 B window
catalog/guard and its own length framing. Reconstruct exact raw
bytes and authenticate scattered 4 KiB output. Uniform BF16-shaped
bits and full 4/32/256 KiB sweeps test fallback and read
amplification. Not an estimate of a whole checkpoint, dedup
against prior versions, disk latency, or a production codec.
