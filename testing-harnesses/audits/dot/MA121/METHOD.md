# MA121 active: CLR signature validation and reference collection

Start from qualified MA119 fe03f476df7ebbf69db9ffcba8e399d1832fdcd10800c65db04fea1a44207ca9 on research/next closed DF43 1d9128d56b31f1c3a7feb1a2d0c6530579cbaf34 (read-only). Publish only audit/dot. LR72 has no preferred engine change.

Audit the physical encoder's derive, exact count and collect passes plus the adjacent compressed-integer/type parser, not the already studied MA115 signature identity normalization. Count parse work by signature kind and width across conventional CLR, SDK tooling and R2R x64/arm64. First compare preserving the necessary reference count from strict admission against re-parsing it, then bounded per-collection stack/reuse versus repeated small allocations. Separate short exact grammar fast paths and parser mechanics from collector changes; compare generated canonical and legal non-minimal widths, mask semantics, identical marking and ordered coordinates, resource-limit category/order and real full wires.

Promotion requires repeatable removed work or attributable allocation reduction, exact native admission/metadata/component/restore parity, no unstable heap growth, and paired whole-engine timing caveated by noise; no new wire format. Keep unselected tested patches and proceed to LR73 without waiting.
