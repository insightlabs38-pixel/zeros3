# MA1367: DF72 recompression often removes the raw LIST opportunity

Four real compact-writer stores; 1,200 objects each. Recorded
verified live root record codecs before and after normal offline
DF72-style raw-benefit selection. The new stores' packed roots
were initially all raw. Every current object verified and read
back byte-exactly after reopen.

| Case | Raw roots after | Root bytes before → after | Whole pack bytes after |
|---|---:|---:|---:|
| Plain 1 KiB objects | 0 / 1,200 | 102,000 → 90,747 | 734,435 |
| Plain 4 KiB objects | 218 / 1,200 | 102,000 → 94,602 | 1,993,372 |
| Long repeated metadata | 0 / 1,200 | 831,600 → 98,773 | 742,325 |
| Opaque base64 metadata | 0 / 1,200 | 1,071,600 → 909,906 | 2,800,809 |

This does not reduce the demonstrated raw-ingest LIST win. It
bounds its reach after recompression. By record bytes alone,
retaining the short plain roots raw would cost about 1.5% or
0.4% of each resulting pack footprint; doing the same blindly
to long metadata would erase substantial compression. A separate
experiment prices only short roots through actual native repack
and signed LIST. Do not change the default from this accounting.
