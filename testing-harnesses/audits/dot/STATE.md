# ZeroS3 Dot research state

- LR32 ACTIVE, owner `d65ff64f6701cb57a749b99fc6924c0e`, lease through 2026-12-05T08:14:41Z.
- Last closed MA46 3e3457c3f53b32853b0ed36c3b6bc2175a2dd8be; test base a87a40f288f58495b4ec8049522ff31cd2fb4d43; current development tip 06bc045ba44eb3d6a88824419384fa438499ae12.
- Next: full primary PDF review and exact live-set experiments against native digestTable, on deterministic repeats, skew and independent held-out inputs. No actual GC changes.

- Five complete primary browser exports (84 pages), including PVLDB 2026, ESA 2026, FAST 2026 and a FAST 2027 prepublication. First exact native SHA/length/first insertion comparisons passed for true CDC, repeats, skew, wide lengths and both widths. Timed build/order/probes and bounded scratch comparison next.

- Exact prefix prototype retained less, but loses to a well-sized hash on unique builds and lookups. Exact ext4 spool preserved identifier order and length with explicit skew refusal and priced read/write cost. Independent native finding: an 8,192-key duplicate update grew the incumbent slot table from 16,384 to 32,768; miss-only version keeps 16,384. Native four-arm scoring and affected maintenance qualification next.
