# MA4226: retained numeric windows avoid reads above the pack layer

Across eight 512 KiB archived ranges per model, a 1 MiB per-body
verified-window LRU relative to a fresh 1 MiB LRU cuts decoder raw-base
requests 29→22 and logical input 7,602,176→5,767,168 B for both
families. Full replay saves one 262,144 B base request per family.
The 16 KiB logical-window cohort cuts 512 KiB input
5,046,272→4,587,520 B. 4 KiB and 128 KiB are unchanged.

The actual packed byte and read-call totals are unchanged within
each matched fresh/reuse pair. The request-local authority layer
already caches verified pieces/spans, so these removed decoder-level
reads do not imply fewer pack reads. The 1 MiB is retained cache
occupancy, not total heap. Latest signed and archived byte controls
remain exact; the measured numeric target is the archived version.

Held as a CPU/copy candidate, not an I/O or elapsed improvement.
Next compare a smaller carry and existing authority caching under
signed sustained traffic, recording cache lifetime against active
bodies and measuring actual copy/CPU benefit. Keep the archive cache
request-local and check error/nonadjacency invalidation independently.
