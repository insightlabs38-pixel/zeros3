# MA1821: qualified combined repack staging and workspace changes

Single reusable patch on DF79 `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. This replaces the three separate patches below if applying as a set; do not apply both copies. This is a distinct bundle from MA1808. Both bundles are based on the same source, so combining them needs one recalculated source stamp.

- MA1815: private bounded descriptors during exclusively locked, raw/hot offline staging and no change to cache-off behavior.
- MA1816: plan pack batch boundaries using capped borrowed views instead of copying candidate lists.
- MA1818: local raw carry workspace reservation and in-place filtering after the existing outside-copy checks.

Combined zero-fuzz application, 8 focused tests, 7 race checks, and Linux amd64/arm64 builds with one regenerated source stamp. Includes actual exclusive wrapper, shared digest/outside copies, controlled pack order, and compressed/multiple-tier fallback tests. The standalone performance results were not added together. No on-disk format or new setting, and no verification- or preflight-scratch experimental patch included.
