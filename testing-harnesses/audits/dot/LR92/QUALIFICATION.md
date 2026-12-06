# Qualification

- Native inner-gate test covered 32 development, 50 held-out, and three
  synthetic controls. All four alternatives on every sampled window
  round-tripped byte-for-byte; the cloned stock encoder also matched the
  production encoder's exact stored bytes and codec.
- An independently selected real H0 challenge confirmed 53 rejected
  windows across four process repetitions with the same encoded byte
  counts. The sample and acquisition rules were fixed before encoding.
- Separate outer-admission accounting uses original prefix logic and
  actual complete stock output sizes, not a projected entropy delta.
  Decoding includes ZeroS3's normal record and block checks.
- All changes are research-only code. No dictionary-qualified policy,
  full tier rewrite, WAN, or production default claim.
