# MA1623: verified-leaf reuse on actual signed multi-leaf parts

Actual J2 multipart pages at the existing layout width. A
controlled opaque body is composed from valid CDC chunks.
Signed UploadPart creates six distinct 2,055-reference
three-leaf roots per history, with shared bytes before or after
one changed chunk. Reopen the journal without a checkpoint.
Both arms already include MA1622's small root memo.
120 exact signed ListParts pages; every part's page root and
ordered roster match before and after replay.

| Distinct-root history | Page reads | Median reopen allocation |
|---|---:|---:|
| Changed first chunk | 24 -> 16 | 1,666,384 -> 1,425,376 B |
| Changed last chunk | 24 -> 14 | 1,666,096 -> 829,088 B |

All measured CPU pairs improved in these small, warm local
tests, but the fixture has deliberate repeated leaves and
doesn't establish broad reopen latency. Only recycle
already-verified matching leaves while replaying; do not
change page width, file bytes, checksum or authority rules.
A clean bounded implementation remains to be qualified.
