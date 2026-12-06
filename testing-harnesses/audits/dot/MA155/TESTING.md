# Qualification

- Three cold staging artifacts match baseline byte-for-byte (54,108;
  15,778; 410,425 bytes). Both copies passed full pack verification.
- Six targeted tests passed: artifact equality, scorer context switches,
  DF23 rebalance and offload, and DF33 selection, small objects and large
  dictionary lifecycle. Rebalance wrote 1,561,222 bytes for 4,608,000
  misplaced logical bytes, equal to MA154.
- Four race tests passed (63.085 s) at worker limit four: exact records
  and artifact test, all ablation scores, explicit context switches and
  native dictionary length constraints. Vet and standalone build pass.
- No changes to engine dependencies, packed format or registry. A full
  package suite is not claimed. Exact reapplication recorded.
