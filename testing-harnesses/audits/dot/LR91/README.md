# LR91: larger serial requests for whole-pack recall

The original recall deliberately bypasses cached pages, yet generic io.Copy
feeds the direct HTTP overlay only 32 KiB at a time. The selected bounded
copy grows lazily up to 256 KiB per command. No parallel staging, remote
format change, overfetch, or weakened local proof is involved.

| Native loopback shape, +9 ms per GET | Original | 256 KiB | GETs |
|---|---:|---:|---:|
| 12 smaller packs | 733 ms | 150 ms | 72 → 12 |
| Three larger packs | 842 ms | 123 ms | 72 → 9 |

Both shapes wrote byte-identical sealed packs, with exact same fetch bytes
(2,282,033 and 2,296,117 respectively). The 32 KiB control retained all 72
requests. Some zero-delay controls were noisy; the measured request-count
change does not depend on timing. Hidden network costs were not estimated.

Held-out native raw 5 MB pack: 154 → 20 GETs; dictionary-bearing LZRC
2.16 MB pack: 66 → 9. Each reverified with unchanged file and remote bytes.
In a deliberate mid-first-response cut, proxy application bytes discarded
were 16,376 B at stock, 131,064 B at 256 KiB, 262,136 B at 512 KiB, and
524,280 B at 1 MiB. Recovery required one retry at every size.

Larger options could win on bigger packs, but 256 KiB captured the first
knee with a smaller retry/memory exposure. Alternatives are archived.
The original per-pack durable verification, visibility and failure order
remain unchanged. No concurrent pipeline was needed for the measured win.
