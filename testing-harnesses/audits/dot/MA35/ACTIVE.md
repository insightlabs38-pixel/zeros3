# MA35 active: exact locator accounting and maintenance scan costs

- Started 2026-12-05T00:23:56Z; run token 8fad208e01c4093ef9d2f28a, reserved through 2026-12-05T01:08:56Z.
- Parent f1f75a7e37331605a45bd3803244b226452c2658 (LR24).
- Qualified test baseline DF37 d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356.
- Audit sparse live-set lookups, dense liveness/manifest probes, and multi-level traversal as separate candidates. Check the same exact physical primaries, live counts, pack eligibility and fixed budget, including retired duplicate copies and tagged/run fallback. No policy loosening, no pack writes, no persistence changes in these candidates.
- Upstream observation 704bca1a2e9560b998ee629c4ed0142cf1b6f5bd still active; don't use its unqualified engine or change its scope.
