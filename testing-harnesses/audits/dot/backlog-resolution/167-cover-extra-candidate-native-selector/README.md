# 167: Actual native in-pack selector with an extra 2048/12 COVER candidate

F15-I019 follow-up to 163's disjoint training JSON gain. Pinned DF139 owner 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Test the promising k2048/d12 as an extra 32KiB candidate with actual in-pack sampling and the owner's current full native ladder/trial selector. Existing selectNativeDictKeep test hook injects the candidate with zero transport benefit; it is newly trained, not a claimed prior carried context. This also favors it on ties. Compare actual native selected dictionary digest, complete pack bytes with both context copies and all content verification on seven 64-record fresh panels. Four varied structured collections (CLDR dates/numbers, Gateway CRD, FormatJS), whole-source window, DEX and ELF. Two rotated pairs per panel.

| Actual pack | Native single bytes | Extra candidate selector bytes | Median combined training+encode CPU old→extra ms |
|---|---:|---:|---:|
| CLDR dates | 178441 | 178441 | 1410→1472 |
| CLDR numbers | 211051 | 211051 | 1481→2046 |
| Gateway CRD | 206273 | 206273 | 1568→2276 |
| FormatJS | 334844 | 334844 | 2372→2445 |
| Source | 1147341 | 1147341 | 3618→4080 |
| DEX | 1378859 | 1378859 | 3351→3882 |
| ELF | 1613889 | 1613889 | 3372→3855 |

The added candidate was never selected in 14 trials; all baseline and candidate selected context digests match and all 28 actual full native packs verified. No storage gain under the actual current selection policy, even for the structured holdouts. Trained context may have been noncompetitive versus larger/stronger native in-pack candidates or sample pricing; this experiment does not claim an oracle rejected every possible candidate. Longer combined CPU in this small paired panel, CLDR numbers/Gateway particularly; timing noisy, zero byte result exact.

Held. Do not add a default extra candidate from previous disjoint-trained single JSON gain. Existing selector already addresses important context suitability and dictionary cost. Different segment sizes may still help a new constrained or mixed workload, but broad default is not supported. Reproduce Go1.27 GOMAXPROCS=2 ZEROS3_LZRC131_ROOT, TestBacklogCover167 with both test helpers. Structured input list, exact content SHA and raw receipts preserved. No cumulative integration.
