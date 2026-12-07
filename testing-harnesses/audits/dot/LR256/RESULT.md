# LR256: first-write size grouping fails the locality screen
**Verdict: no engine patch; close this placement heuristic.** Eight online strategies × 72 controls/configurations per receipt stream, 1,152 rows. All 108 cleaning order baselines were checked against the independent LR254 script. With collection disabled, identical payload prices and <0.007% write inflation isolate grouping from recopy.

* No first physical write was a previously seen digest in any cell, so that online key cannot separate incoming data here. Carry age contributed no measurable storage improvement.
* In full archive layouts the size splitter increased the median retained-root pack visits 44.7% and saved no writes.
* In file-local layouts the size splitter's median total write reduction is 1.55%, with cells ranging from a 2.18% increase to a 14.77% decrease. The median locality cost is +41.6% pack visits, up to +170.1%; with collection disabled it is still +40.6%. The age combination did not restore locality.
* Root pack visits are modeled whole-tree touches, not individual file latency. This work rejects the tested clustering key in this workload, not all policy designs. A distinct next question is whether preventing immediate recopy via thresholds/deferred collection trades bounded slack for comparable writes *without* changing placement.

Run `PYTHONPATH=../LR254 python3 first_write_lifetime.py records.jsonl`. [Source](first_write_lifetime.py) · [Compact per-policy results](raw/result.tsv) · [Trace hashes](raw/receipts.sha256).
