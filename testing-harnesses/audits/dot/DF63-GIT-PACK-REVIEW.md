# DF63 Git packed-object review
- [MA829 single qualified patch](MA829/RESULT.md): reuse the DEFLATE decoder already owned by each private reader and reset it for each stream. Application and authority not changed. [MA826](MA826/RESULT.md) separates its large native cost reduction from the minor scratch-buffer effects and short fixture controls.
- [MA820](MA820/RESULT.md) holds child-list borrowing and retired-frame clearing as possible further work: tested roots, sample outputs and CRC/identity receipts, no material aggregate allocation result.
- [MA830](MA830/RESULT.md) shows Resolve dominates the remaining parse+resolve cost. [MA832](MA832/PLAN.md) tests reuse only where the program or resolved payload cannot remain reachable. [LR380](LR380/PLAN.md) records the storage literature and pinned Git pack fixture process.
- Exact DF63 source stamp included. Recompute the one stamp and verify per-kind producer fingerprints when composing with [the independent Zstd portfolio](DF63-ZSTD-READ-REVIEW.md). Audit branch only.

- [MA832](MA832/RESULT.md) found a second, OFS-specific memory improvement after inflater reuse. [MA833](MA833/RESULT.md) includes the qualified bounded patch; no REF-general or additive lifetime claims.

- [MA834 native build proof](MA834/RESULT.md): OFS construction uses 20–24% less CPU and 54–55% fewer allocated bytes, with exact output and rep IDs. REF remains near parity.

- [MA838](MA838/RESULT.md) qualified exact REF payload promotion. [MA836](MA836/RESULT.md) shows resolver-only gains; [MA835](MA835/RESULT.md) and [MA837](MA837/RESULT.md) preserve held alternatives. [LR381](LR381/PLAN.md) follows independent source locality.

- [MA839 native REF evidence](MA839/RESULT.md): 21–26% less construction CPU and 52–53% fewer allocated bytes. Large OFS near parity. Small SHA256 REF slower in this set; long SHA256 not yet tested.

- [MA842](MA842/RESULT.md) extended the REF construction evidence to verified SHA-256 packs. [MA843](MA843/RESULT.md) qualifies single-piece read borrowing independently of the [LR382](LR382/RESULT.md) Git range experiment.
