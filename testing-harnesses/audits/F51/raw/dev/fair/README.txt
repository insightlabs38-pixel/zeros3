Dev fairness rows (f51lab mixed; SYNTHETIC random bodies). Files in rows.jsonl.gz by label:
alone/mixed/mixed-unb: pin (FIFO gate; -max-concurrent-uploads -1 for mixed-unb), client signs bodies.
pin-N/cand-N (dev-*): pin vs candidate fair gate, client signs bodies (client CPU confounds).
cand-bulkN (dev-sweep-cN): candidate with N bulk clients.
cap-N (dev-cap-*): lab-only share-cap build, client signs bodies.
u-*: client sends UNSIGNED-PAYLOAD with cheap xorshift bodies (low client CPU): u-alone, u-pin-rN, u-cand-rN, u-cap-rN.
