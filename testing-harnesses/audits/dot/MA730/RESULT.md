# MA730: Reuse immutable history keys during replay snapshots
- Three same-binary arms on closed DF62, Go 1.27 linux/amd64: stock, MA725 capacity hint, and direct singleton-layer traversal using immutable keys plus the same hint. Exact result order and identity/sequence on native replay and checkpoint; seek/empty/exhausted controls also passed. No special path on checkpoints or multiple layers.
- Real-name uniform history (2,160 versions): allocated B/snapshot **286,720 → 131,424 → 90,456**. Direct vs hint CPU 0.726, wall 0.642 (each 7/7).
- Real-name skew (2,385 versions, up to 48 per key): **384,264 → 114,280 → 98,648**. Direct vs hint CPU 0.770, wall 0.733 (each 7/7).
- Short/no-history: all 344 allocated B per snapshot. Direct/stock CPU 0.984; short control passed. Both retained-history sizes surpassed the 12% incremental memory gate. Exact allocation sizes are fixture-dependent.
- The measured variant is not yet a clean source patch. Qualify exact transposition over DF63 with scoped race/vet/build and unchanged producer table. If qualified, keep MA725 as the smaller alternative; do not stack the two history changes.
