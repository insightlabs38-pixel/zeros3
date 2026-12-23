# DF135-I4: static operation columns with native LZRC literal and residual blocks

**Held independent experimental coding variant.** Exact DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`. The test keeps every native static instruction/move/base column and raw bit stream unchanged. Literal and residual substreams each choose current static coding or exact native LZRC, explicitly charging one stream mode byte and actual stored length. The independent decoder is a narrowly adapted copy of the native static lowerer; it changes only the two stream decoders, preserves their validated lengths and all native instruction checks, and produces a program exactly equal to the current native selected frame. Native original programs also reconstruct exact target bytes. A candidate is priced against actual native publication, not only the static coder, and must beat the incumbent with changed frame-length varint charged.

Use the six actual native envelope panels of unit091: two consecutive Go source and corresponding Go ELF type-section pairs, Gateway CRD and CLDR dates release pairs. All frame exact-operation/target checks pass. Compare actual envelope bytes, and decode CPU elapsed on selected frames only across 12 arm-rotated repetitions.

| Panel | Actual native envelope | Best hybrid envelope | Saved bytes | Stock vs hybrid selected-frame decode time |
|---|---:|---:|---:|---:|
| Go source 1 | 27,477 | 27,247 | 230 | 3.35→12.37 ms |
| ELF types 1 | 231,480 | 231,317 | 163 | 42.39→38.79 ms |
| Go source 2 | 98,980 | 97,649 | 1,331 | 35.76→60.82 ms |
| ELF types 2 | 293,180 | 292,646 | 534 | 33.21→31.30 ms |
| Gateway CRD | 49,478 | 49,478 | 0 | no selected frames |
| CLDR dates | 22,754 | 22,754 | 0 | no selected frames |

Native static-only payloads themselves improve on multiple streams, but current native publication already selects other coders for much of the ELF and structured input. Real full-envelope benefits are only 0.07–1.34%, with 1.7–3.7× slower source-frame decoding. ELF selected-frame time is modestly lower but savings are just a few hundred bytes. No default/format adoption is justified. If a new generation is otherwise planned, the compound coder may be worth testing with explicit codec-by-age/read-rate prices and genuine archive-only datasets. No weakening of integrity or native feature checks.

Reproduce on exact Go 1.27.0 owner with the two test files in code, corpus root ZEROS3_PRED91_ROOT, source and ELF hashes matching raw and Gateway/CLDR release provenance from unit091. Run TestBacklogHybrid101. Full native exact focused panel passes. No authoritative source or cumulative change.
