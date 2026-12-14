# LR814 — Dead-page discard helps only when expiry clusters

Two exact DF91 sealed groups were copied to non-native ext4
shadows. Protected header, seal, and every live frame; punched
only whole 4 KiB ranges containing simulated dead frames. Every
survivor's bytes at the original offset still matched. Each
group started at 1,454,080 allocated bytes.

| Simulated dead frames | Scattered expiry released | Contiguous expiry released |
|---:|---:|---:|
| 25% | 0 B | 253,952 B per group |
| 50% | 0 B | 516,096 B per group |
| 90% | 8,192–12,288 B | 937,984 B per group |

Actual disk allocation reinforces the locality condition from
DisCoGC: a low live-frame ratio alone does not make pages
reclaimable. Existing seal/recovery semantics do not recognize
intentional holes or elided historical frame bytes. Hold a
native format; prioritize verified copying reclamation instead.
