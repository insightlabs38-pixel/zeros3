# LR386: exact Git index sharing narrows the metadata model
Offline recreation of the native Git table and sorted object-ID-to-zlib-digest index matched both existing native component SHA-256 receipts for each of **14** production-built Git representations. Compiled Git verified the original native pack interfaces independently.
- Controlled: all eight raw recipe tables are distinct (400,018 B). Of eight raw sorted indexes, four are distinct: **237,568 of 475,136 B**.
- Natural: all six raw recipe tables are distinct (437,623 B). Of six raw indexes, three are distinct: **255,372 of 510,744 B**.
- The index deduplication is already real through content addressing: OFS and REF forms of the same set and hash width share that exact index. Read [LR385](../LR385/RESULT.md)'s metadata counts as serialized pre-sharing bytes, not live bytes. With only REF after expiry, all those per-family indexes are still needed, explaining why the single-form retention counterexample remains.
[Native digest match](raw/native-check.txt), [actual retained extent evidence](../MA855/RESULT.md).
