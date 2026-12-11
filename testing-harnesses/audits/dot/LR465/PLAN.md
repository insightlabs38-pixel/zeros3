# LR465: price duplicated publication metadata after seal

[XLL (NSDI 2026), §§2–4](https://www.usenix.org/system/files/nsdi26-shawger.pdf)
eliminates repeated *value* persistence across distributed consensus
and local storage, with a pointer-based recovery protocol. ZeroS3
already stores payload chunks separately. Its opt-in publication-unit
mode deliberately keeps a second copy of the visibility journal
frames to recover acknowledged writes if the journal is missing its
recent durable prefix. Whether this duplication matters is an
accounting question before it is an architecture question.

Use authorized local fixtures only. Compare split and unified modes
at 1 KiB, 64 KiB, and 1 MiB using identical deterministic contents
and retention. After actual seal, verify each authenticated unit's
frames are exactly the bytes at its visibility-log offset, and charge
record framing/index bytes as well as the unit body. Do not publish
keys, frame contents, or raw store files. Cross-check the unit is
not a live CAS record. Compare native 50% dry-run selection with an
explicit 100% ceiling and record what the latter has to copy to
recover the overhead, then reopen and verify current object bytes.

Do not drop one copy from an active segment or dilute the existing
recovery guarantee. A format proposal would require both material
steady-state cost and a new proof of durability, not an inference
from XLL or from a shorter write benchmark.
