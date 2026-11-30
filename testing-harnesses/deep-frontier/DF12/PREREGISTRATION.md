# DF12 preregistration

Status: OPEN. Start from the closed DF11 checkpoint `cac696f`. Evaluate
hierarchical byte content through DF12 only.

## Questions and mechanisms

1. Measure whether content-relative landmarks pull exact byte leaves back
   into alignment after an edit or a move. Compare native CDC and its
   native delta combination with a flat landmark arm at several comparable
   scales. Select centered minima of rolling 32-byte ranks with deterministic
   rightmost tie handling. Force cuts only for the physical maximum.
   A landmark survives whenever its complete rank neighborhood survives.
   Consecutive interior landmarks have a minimum separation, while the
   maximum depends on an explicit cut. Repeated and monotone rank streams
   can have no interior minimum for long spans.
2. Reapply centered minima to the fine record digest sequence. Compare
   flat fine references, a fixed-count tree over the same fine leaves,
   and a locally parsed concat tree. Charge nodes, digests, length checks,
   root metadata, record/index overhead, and pack allocation. Keep
   construction levels bounded at the existing native depth. Test whether
   exact repeated and moved groups lower retained metadata, and whether
   alignment wins survive across multiple scales. Measure range work for
   route lookup and selected leaf hydration separately.
3. Investigate selective descent in multiscale fragments. Each distinct
   coarse span can stay a raw record or become a concat typed by its
   fine children. Don’t charge a fine record twice when several distinct
   spans share it. Reduction to minimum-weight closure gives an exact
   solution for independent packed-record prices and a fixed two-level
   catalog: selecting a split implies selecting every required fine leaf.
   The optimizer prices root role overhead and node and leaf records,
   with one small exhaustive oracle to detect an incorrect reduction.
   This model cannot optimize general pack dictionaries, allocation
   rounding, retirement transitions, or alternate coarse boundaries.
   Compare all-coarse, all-fine, full hierarchy, and selectively refined
   storage. Recheck actual allocation after placement and pruning and
   keep CDC available when more elaborate closures lose.

Develop against raw Lua source tar releases, existing structured
fixtures where suitable, and constructed edit, relocation, unrelated
high-entropy and adversarial repetitive cases with fixed seeds. Do
not use a synthetic panel to claim external benefit. Freeze the exact
confirmation implementation, eligible modes and prices before the
first confirmation measurement. The registered authentic histories
are GNU M4 original tar bytes and gzip release bytes, Debian BusyBox
static ELF members, and MDN browser compatibility JSON release data.
Source URLs, extraction, compressed and exact object hashes are pinned
in the fixture manifest. Package extractors will never run executables.
Re-fetch from the pins in reverse order independently of the first copy.

## Native evaluation and decision

Use real signed PUT, signed exact whole/4 KiB/64 KiB GET, native archive
with the applicable DF11 options, optimized CDC with native delta and
applicable semantic transforms, and actual snapshot, history prune,
placement and GC. Record full allocation by state, components and
metadata, compilation/proof and physical stage/retirement writes,
peak sampled heap, and authenticated record fetches as available.
Reuse native closure, authority, proof, packing, and reproducers.
Test transfer and exact repair if an opt-in integration is justified.
Measure warm and, for final choices, isolated cold native reads with
DF4 cache and coalescing disabled. Keep speculative algorithms isolated
and preserve unsuccessful evidence. Do not extrapolate a general
frontier from a single content class. Preserve wire identity and the
existing production defaults.

## Literature and transfer

Signature encoding alternates run collapsing and bounded locally
consistent blocks. Its interior representation is independent of
outside context beyond short margins on each level. The proof assumes
run collapse and alphabet reduction; it does not imply that naive
digest minima have bounded maximum gaps. [Nishimoto et al., §§ 2–3](https://arxiv.org/abs/1605.01488)

Dynamic strings construct locally consistent trees by alternating runs
and oriented pair contractions under shared signatures. A concat can
reuse interiors by reprocessing boundary fringes. Our study prices
whether this shape survives disk proof, signed seeking, and independent
authority leases. It does not inherit the paper's update or equality
bounds. [Gawrychowski et al., §§ 3, 6](https://arxiv.org/abs/1511.02612)

Jeż's recompression proof relies on removing a constant fraction of a
symbol sequence in each phase and bounding productions using LZ77.
Balancing a preexisting straight-line grammar can give logarithmic tree
depth with a constant-factor grammar increase. Neither result prices
32-byte content addresses, external index records, or file allocation.
[Jeż](https://arxiv.org/abs/1403.4445) · [Ganardi, Jeż and Lohrey](https://arxiv.org/abs/1902.03568)

The grammar random-access bounds assume indexed transitions and in-memory
grammar navigation. Under actual storage, charge both byte narrowing and
physical fanout. The native concat tree offers a bounded hierarchy on
which to measure that difference. [Bille et al.](https://arxiv.org/abs/1001.1565)

FastCDC's chunk-size normalization deliberately controls small and large
chunks. It is an important counterpoint to window-local landmarks with
a separate maximum-size fallback. A fair comparison must include limits,
effective size distribution, and native packed economies.
[Xia et al., § 4.4](https://www.usenix.org/system/files/conference/atc16/atc16-paper-xia.pdf)
