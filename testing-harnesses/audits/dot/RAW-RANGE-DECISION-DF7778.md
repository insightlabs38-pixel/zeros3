# DF77/78: preserving archive dedup while serving narrow ranges

**Recommendation:** Keep CDC as the default. Adopt independently qualified improvements to the existing remote index if useful, but keep the proposed local proof reader research-only until it has a justified lifecycle. Neither adding smaller chunks to every ingest nor eagerly building indexes after every repack is supported by these measurements.

| Question | What the native results establish |
|---|---|
| Can existing restart blocks help? | [LR566](LR566/) and [LR567](LR567/): 16 KiB blocks were a good narrow-read point on tested text and ELF; SQLite needed 32 KiB to stay within the same pack-space budget. Wide reads had much smaller byte savings with more calls. Already-deflated ZIP stayed raw. |
| Do smaller ordinary chunks make ZIP reads cheaper? | [LR568](LR568/) and [LR570](LR570/): yes on narrow reads, but fixed chunks increased retained pack storage and writes. In the shifted archive control 8 KiB chunks cost 79% more retained pack bytes than CDC. |
| Can a separate local index preserve stored bytes? | [LR569](LR569/): yes in a sealed in-memory prototype. 16 KiB grid used about 5 KB serialized per 1.8 MB ZIP, with 77–84% fewer file bytes in narrow reads. No method to authenticate a persisted local index was added. |
| Is setup cheap enough to do eagerly? | [LR572](LR572/) halves verified setup bytes. [LR575](LR575/) still shows eager builds increase natural release traffic, despite reducing it on the offset-shift control. [LR574](LR574/) shows a warm data cache can erase byte savings entirely. |
| What can be reused today? | [MA1736](MA1736/) combines the qualified one-pass raw builder and compact cache descriptors for the **existing remote index**. No pack format, protocol, local default or layout migration. |

For a local prototype, compare proofs learned from already SHA-verified whole records against both a small and roomy data cache. Charge setup, file calls and retained metadata separately. Tie eligibility to the exact sealed pack identity; retire evidence when that identity leaves the view. Fall back to the incumbent whole-record verification if proof metadata is unavailable. Before persistence, require a durable authenticated binding, round-trip recovery, budget and deletion semantics; do not treat an unbound side file as proof.

Branch scope: audit/dot only, engine base 6f3505b4ce112793e6ea6245bd2485b0f8933416. Keep experimental read evidence separate from any request to change production defaults.
