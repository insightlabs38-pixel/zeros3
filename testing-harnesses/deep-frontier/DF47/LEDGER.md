# DF47 LEDGER

## Claim
- Run token: 2c5284a3d0c09c0ffc94ee4cb01f047c
- Claimed: 2026-12-06T23:25:34Z, lease until 2026-12-07T00:10:34Z
- Source: research/next 1c8e7a66 (DF46 close, DF46_PARTIAL), engine d8929699
- Frozen main: 2ac9caba60cc050a595cefef7b791aa718803c0e (untouched)
- Heartbeat 23:37Z (entry mis-stamped 23:43Z; lease until 00:22Z): Phase A traces done, M1 (plain carry) prototype in tree

## Reconciliation (23:25-23:35Z)
- Predecessor: DF46 close `DF46_PARTIAL` 1c8e7a66 (engine d8929699): root-qualify 2273 = 2025 pass + 248 skip;
  authority hook 1916 + 237, native 109 + 11, G1 PASS. Adopted M1 lead order + cold carry (LZRC records with kept
  dictionary). Handoff: D46-I4 multi-dict packs, I8 manifest-independent cuts, I9 kept-dict bound.
- Audit branch audit/df-f7-f14 at b965e7f6 (F21 close NEGATIVE): F21-I003 "carry coded records through repack"
  is this batch's question. No later Duet commits.
- Heartbeat 23:56Z: lease until 2026-12-07T00:41:28Z; M1 plain carry, M2 preset keep, live-cover guard in tree (dev)
