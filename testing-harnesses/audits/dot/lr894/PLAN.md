# LR894: Transpose full pin proofs to reuse checked pieces at low memory

[Declarative IO, OSDI 2026](https://www.usenix.org/system/files/osdi26-athlur.pdf)
shows that scheduling flexible maintenance work can matter more than
retaining a cache between passes. Apply the same principle within one
ZeroS3 proof pass, not by weakening it: resume independent SHA-256
states one piece at a time over a bounded group of already-resolved
pins. The production authenticated resolver still reads every needed
piece; every body still computes its full digest independently.
MA3274 showed eager flight sharing does not help the tight serial
case. A one-piece round-robin can expose reuse even there if pieces
have approximately the same offset across versions.

Test genuine same-offset shared, completely disjoint, and shifted
piece sequences (negative holdouts), plus independent missing and
mislabeled pin diagnoses. Price widths 2/4/8, 128 KiB and 1 MiB
pool sizes, normal and race. Count actual storage entries/declared
length and profile allocations, keep body checks intact and no
default. This fixture excludes delta/windowed bodies and isn't a
whole verifier benchmark.
