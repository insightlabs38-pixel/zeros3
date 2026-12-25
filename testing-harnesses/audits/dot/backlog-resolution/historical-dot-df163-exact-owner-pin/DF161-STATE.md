# DF161 state

- Status: DF161_READY. Contributor slot 2 of group DF160/DF161/DF162/DF163. DF163 integrates, qualifies and publishes.
- Owner token: df161-6106a8702d07. Lease RELEASED 2026-12-24T02:33:53Z; renewal stopped.
- Baseline pin: research/next a09ef74d6b356fcd7e999af3d781603c6b284339 (DF156_COMPLETE DF157_COMPLETE DF158_COMPLETE DF159_COMPLETE
  DF156_DF157_DF158_DF159_INTEGRATED, all leases released), engine blob 6e979bc3fb2b6cc7b3405e43341d73991972dd74.
- Predecessor slot DF157: READY e0649a74, lease released, merged in the pin. No recovery was needed.
- Candidate: commit ba1493c8146403940eff721536b50cfe7869085c; zeros3.go e24f843358e77da58a3a88d65813808b3a718cbc, zeros3_df161_test.go 0ffe84240631e55b64f653a2e58416e253883431.
  The commit after it holds only this file.
- Evidence on that engine: raw/tests.txt, raw/unprivileged.txt, raw/serve.txt. raw/read.jsonl and write.jsonl ran on 1ac3990f, which differs in the
  owner of new inodes (native commands only), the source map and comments. raw/dev.md ran on earlier engines.
- Not run here, by assignment: scripts/validate.sh fast and authority, or any blanket suite. The producer stamp is stale until DF163 regenerates it.
- Remaining obligations: none. Handoff notes: README.md, "For DF163".
