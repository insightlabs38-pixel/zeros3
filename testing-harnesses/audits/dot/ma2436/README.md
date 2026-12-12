# MA2436: qualify exact reserve in proven multipart completion

Apply MA2423's exact pre-count and one-shot reference copy to the frozen DF84/85 engine. The stock comparator lives exclusively in test source. No change to feature flags, persistent format, CAS fetch/validation order, proof predicates, fallback or body hashes. Qualify feature-on signed restart/representation/unaligned cases, linked part pages, default control, Go producer identity, targeted races and Linux architectures. Preserve experimental numbers as method-only; this clean run does not claim upload throughput.

## Verified qualification
Clean blob `af228695c35fcb573118a8aa44d92ddf7a4ee8d6`, SHA-256 `3475241f4931c8f90d949f9bdc74dfdf134d13e43d004dacd02ed892940733cc`. Exact zero-fuzz patch, seven focused checks, four targeted race checks, producer identity, and both Linux builds passed. Exact native signed aligned completion after reopen still issues zero payload reads; valid multipart replacement still follows the ordinary reader when its proof is not usable. No default change, no new wire/durable format and no full completion throughput claim.
