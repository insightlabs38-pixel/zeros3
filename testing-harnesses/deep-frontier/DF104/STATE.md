# DF104 state

- Owner token: df104-795629c030ba (DF104 even contributor; DF105 is integrator and sole publisher).
- Baseline: research/next fd67455d9c279035b245be27afa2ca89ae38c463 (DF103_COMPLETE, engine tree d2829c31), same as DF105's claim.
- Lease: active, expires 2026-12-15T08:47:04Z (UTC).
- Last checkpoint: byte-debt trigger committed; root-table scans, multipart capture, MA3268/MA3276 ports in progress.
- Interfaces for DF105: Journal.end (atomic mirror of writeOffset, stored at every advance; keep it if the
  append path changes); nsConsolidateAt also fires on nsDebtDue (no Journal.mu under Store.mu); nsState.pubEnd/pubBytes.
- Remaining work: E txnUnitsOf; README/receipts; DF104_READY.
