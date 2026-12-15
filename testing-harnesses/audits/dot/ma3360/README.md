# MA3360: resident verified archive payload copy trial

Ordinary/race exact on native LZRC/DEFLATE envelopes.
Reuse only bytes entirely inside the current verified
whole-piece backing, never from a sparse span or across a
piece boundary. LZRC output owns a separate decoded program.

| Whole-body fixture | Copied payloads, stock → trial | Scratch bytes avoided |
|---|---:|---:|
| JSON | 8 → 1 | 18,852 B |
| Relocation | 5 → 4 | 10,991 B |
| DEFLATE control | 0 → 0 | 0 B |

CAS bytes and fetch counts matched exactly. Sparse controls
did not borrow anything. These counters price scratch
avoidance, not wall-clock or total retained heap.
[LR911](../lr911/README.md) shows how a borrowed piece may
keep larger otherwise-evictable backing live. Hold this arm
before defaulting; prove real packed lifetime and cache
pressure on the retained backing, not only allocation counts.
