# MA4222: place the actual client's first suffix boundary

LR1012 measured new DuckDB queries requesting a 16 KiB suffix followed
by the missing prefix when prefetch is enabled, or the 8-byte trailer
and full body when off. End-64's 64 KiB body frame straddles this actual
boundary. Compare stock, inline trailer only, End-64 and a 16,376 byte
terminal body component plus preceding 64 KiB body chunks. Obtain both
true signed ranges and whole bytes on the same ext4 controls.

Replay both exact sequences against the actual native range API, once
with parsed-root caching disabled and once with the ordinary parsed-root
budget. Attribute packed representation-source reads per request, without
equating parsed metadata hits to actual data hits. Report 4/8/16/32/64 KiB
suffixes, both client sequences, typed data, whole metadata, and exact
disk blocks. Do not force policy adoption or change Parquet wire bytes.
