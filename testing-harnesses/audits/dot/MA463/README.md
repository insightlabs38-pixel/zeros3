# MA463: size a seek's history ring to the visible plaintext
**Consistent allocation reduction; cumulative qualification pending.** The sequence predictor needs full-window hash bucket geometry to preserve collision behavior and matching decisions, but the ring of prior positions need only cover the plaintext that the current seek can ever see. MA463 builds on MA461's scope gate; it keeps the hash width, candidate order, logical window, reach proof and compressed output untouched.

- All eight authentic sparse panels and the six mixed raw/model control cells were byte-exact. They used original native stored representations. Allocation volume dropped **9.3–40.6%** across all eight authentic sparse panels. Zlib -3 (nine reads) went from 228.4 MB to 135.8 MB per panel, about 10.3 MB less per read.
- Mixed model-only 4 KiB with reach metadata: 40.3→31.7 MB allocated. The cross-model example fell 39.2→30.5 MB. Cold plaintext and requested units were exactly unchanged with either reach policy; no new gain for raw-only over MA461.
- Wall clock was mixed and noisy; Lua -9 and nginx -9 improved both orders, Lua -3 worsened. These are Go allocation bytes, not resident memory or a latency guarantee.

Base for direct patch: `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`. Control is MA461 `a5f533adaba25d571b3da241b044e82d612b4a44137dcb31bad3c2`; treatment `b9df3685a79d6589af8d61756de3cea01559a31d519f16d68310c8511f562c28`. The MA463 patch is a replacement for MA461, not an additional diff on top. Forward proof on the current selected stack is in progress, with a distinct source/embedded-release fixture.

Use MA461's mixed fixture and MA455's eight archive fixtures, plus both MA461 and MA462 native harnesses. Run `go test -run '^TestMA46(1|2)' -benchtime=100ms -v -count=1` in matched A/B then B/A processes. Use the MA462 comparer for the authentic panel.
