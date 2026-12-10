# MA995: exact compact decoded executable lookup, native trace screen

[ESA 2026 k-perfect hashing](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2026.20), [SEA 2025 PtrHash](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.SEA.2025.21), and [2026 Ribbon](https://publikationen.bibliothek.kit.edu/1000191446/177619178) distinguish retrieval from exact membership and emphasize memory locality. ZeroS3 must reject every unrelated raw integer exactly. This experiment uses neither a probabilistic filter nor a perfect-hash dependency. Both 8-byte row variants store and compare the full key; narrow addresses use a 64-bit base and exact offsets.

Instrumented production replay restored both real Go executable images exactly, collecting 140,672 ELF and 115,760 PE lookups (57% and 48% hits). Both candidates checked each lookup and every actual roster entry against the incumbent, including zero-value and wide-span controls. Eight rotated comparison rounds; ratios medians of pairs:

| Arm | ELF build allocated bytes | PE build allocated bytes | ELF natural lookup time | PE natural lookup time |
| --- | ---: | ---: | ---: | ---: |
| Go map | 295,600 | 147,824 | 1.00× | 1.00× |
| 10-bit fanout + exact sorted entries | 70,400 | 54,016 | 0.905× | 0.698× |
| Exact open addressing at ~80% | 81,968 | 65,584 | 1.102× | 1.032× |

The sorted builder took 3.17–3.28× longer; the open builder took 0.25–0.28×. Random-shuffled lookups differed by up to +11%. These builders receive a preexisting ordered row slice and exclude serialized-table parse and cache insertion. They are not authorization for a default swap. Next step is a bounded exact builder from existing bytes, fallback to stock when unsuitable, and independent native signed replay. No wire or on-disk changes.
