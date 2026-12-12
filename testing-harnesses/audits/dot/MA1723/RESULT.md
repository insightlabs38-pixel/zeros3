# MA1723 | Reuse the over-read portion of the record header?

Audit-only default-path experiment. If a restartable range request's payload overlaps bytes already fetched while validating the local block table, serve the overlap from that prefix and read only the remaining suffix. Leave optional aligned-window reads, remote reads, and all checks unchanged.

All 384 native signed ranges matched. Whole-record controls were exact for returned bytes and call counts. In blocked 4 KiB ranges, B5 text fell 646,775→642,959 returned bytes (0.6%) and release source 516,845→510,797 (1.2%), with no call-count savings. Wider-range totals varied in the wrong direction within this run and do not establish a benefit. The overlap is too small for another reader adapter. Do not select a patch; test reducing speculative prefix size separately, where the extra-call cost can be measured.
