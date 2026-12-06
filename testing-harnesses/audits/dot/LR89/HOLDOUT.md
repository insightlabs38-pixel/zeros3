# Frozen LR89 holdout, first exact size result

Fixed adaptive/3 from development, verified by the previous commit. HDFS did not improve and fell back. Apache was 6,640 bytes versus a 9,837-byte best equal-seek baseline (32.5% less). OpenSSH was 12,230 versus 15,075 (18.9% less); Go source and entropy did not change. Rows charge frame header, record/index, escape and recipe metadata. No timed native comparison yet, no production codec selected. Test a compiled static decoder and charge its per-extent byte-count field and decoding cost; keep matches and negative domains.
