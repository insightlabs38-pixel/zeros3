1. Test mixed-size resident caches against native storage histories before
   selecting compact storage at every cardinality. A direct-row path for
   very small sidecars may be a better latency/heap tradeoff than bytes
   saved at that size; keep byte-budget effects separate.
2. The stored wire directory itself already has reserved zero bytes.
   Do not spend a format bump for those bytes without cost-weighted evidence
   on real stub-heavy stores and verification of downgrade compatibility.
3. Audit construction separately (MA150): build temporary input tables and
   flat sidecar bytes without rematerializing the authenticated payload.
