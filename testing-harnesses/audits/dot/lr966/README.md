# LR966: principal risk of cross-tensor entropy tables is drift

[NeuralZip, October 2026](https://arxiv.org/pdf/2610.09916)
shares codebooks across chunks with similar distributions and
separates sharing from packing; pooling arbitrary models is
not the paper's algorithm. [Unweight, April 2026](https://research.cloudflare.com/papers/unweight-2026.pdf)
uses a 16-value palette and verbatim outlier rows.
[ZipServ, ASPLOS 2026](https://arxiv.org/html/2603.17435v1)
exploits exponent neighborhoods with hardware-specific decoding.
Here CPU on-disk independent windows, not tensor-core latency,
determine which ideas transfer.

On LR964's nine pinned BF16 slices, fit each tensor table on
the first 128 KiB and score the other 384 KiB. Cross-family
training sees only the calibration prefixes of the other two
models. Use up to 15-bit code lengths, actual zlib Huffman-only
bytes as the local reference (not Go's pack codec), 41 B guard
and catalog, full 128 B full-alphabet or 24 B palette table and
4 B code length. The palette stores a raw 64-exponent row if
any exponent misses its alphabet, with a one-bit row map.
Report length-accounting bytes, not a native encode/decode test.

| Window | Guarded tensor table | Guarded palette | Guarded cross-family |
|---:|---:|---:|---:|
| 2 KiB | 0.70% less | 0.71% less | no savings |
| 4 KiB | 0.25% less | 0.26% less | no savings |
| 8 KiB | 0.06% less | 0.06% less | no savings |
| 32 KiB | no savings | no savings | no savings |

Forced cross-family use costs 9.0–9.9% extra across sizes; the
palette needed roughly 0.7–8.7% verbatim rows among tensors,
and forced per-tensor Huffman also lost in aggregate. A guarded
model only uses a table if all its charged bytes beat the local
option. Keep shared tables out of the candidate set for now:
the small-window win does not justify a new dependency per range.
This does not reject NeuralZip's per-block table assignment or
its packing method, and does not compare inference throughput.
Run: `python3 lr966/price.py lr964` after acquiring LR964 inputs.

Independent scattered 4 KiB reads: 61 per sample, same per-window
charges, plus the table once per cold read that needs it. The
4 KiB trained table flips from 0.283% less warm traffic to
1.362% more cold; the palette flips from 0.266% less to
0.054% more. At 2 KiB, only the small palette retains any cold
win (0.237%). These are encoded bytes, not physical traffic,
and reinforce the no-format decision.
