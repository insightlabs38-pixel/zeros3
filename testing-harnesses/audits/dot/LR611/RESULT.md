# LR611: Small-pack parity economics depend on expiry and damage geometry

[ACOS (FAST ’26)](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
places erasure coding after sealing and uses explicit local and global
protection. [DRBoost (FAST ’26)](https://www.usenix.org/conference/fast26/presentation/niu)
separates coding layout from storage/read layout. [LESS (FAST ’26)](https://www.usenix.org/system/files/fast26-cheng.pdf)
shows why repair seeks and bytes should be charged separately.
[WiseCode (OSDI ’26)](https://www.usenix.org/conference/osdi26/presentation/cai)
is an example of scalable wide-stripe repair, not evidence that a wider
single-XOR stripe is equally robust. [Warm Blob Storage (FAST ’25)](https://www.usenix.org/conference/fast25/presentation/gan)
specifically motivates charging the tail of a small-blob distribution.

`python3 model.py` evaluates the existing DF79 sidecar-size formula,
4 KiB file rounding, and four deterministic 256-pack distributions.
Hypothetical whole-pack groups of up to eight pay one parity member,
per-member digests and a 48-byte/member directory allowance.

- Arrival-order groups used 14–41% of incumbent **parity** space at
  enrollment, but could pin 68–70% of original data across staggered
  expiry; late total space was as much as 4.1–6.5× independent sidecars.
- Matching expiry and size reduced modeled parity space to 18–26% on
  staggered fixtures without pinning expired peers. Uniform selection of
  one failed pack still required helper/parity bytes totaling 5.3–6.6×
  target bytes across those fixtures. Two unavailable pack members share
  the same single parity in a group; per-pack sidecars do not create
  that coupling.
- Smaller isolated blocks (e.g. 32 KiB) instead reduced modeled parity
  space to 16% on the wide staggered fixture, with no cross-pack links.
  This is not equivalent protection: only ~88% of possible alignments
  of a 4 KiB contiguous region fall wholly within one 32 KiB member,
  vs ~99.6% within one 1 MiB member. These are alignment bounds, not
  recovery probabilities; stripe boundaries and failure placement matter.

No format or policy change proposed. Retain independently authenticated
sidecars. An actual co-expiry design needs observed retirement timing,
availability/fault-domain assumptions, peak migration bytes, pinned-helper
accounting, and physical repair traffic. No cloud durability inference.
