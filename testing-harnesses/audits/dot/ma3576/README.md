# MA3576: verified straight-line multipart scratch
Compared separately: Reader copies the current record before
fetching the next; the prefix worker writes each verified
chunk into SHA before moving on. Actual 7 MiB parts used
native raw and compressed packs, with independently checked
codec presence and exact stream/hash in ordinary and race.
The default-layout lane was misleadingly labeled loose,
not independently forced loose; it is not a loose result.

Median cumulative allocations per native operation (two
stocks versus reuse, five price pairs):
- Raw reader 7.77/7.77 -> 0.40 MB, prefix 7.76/7.76 -> 0.39 MB.
- Compressed reader 9.56/9.59 -> 0.65 MB, prefix 9.59/9.55 -> 0.68 MB.
Candidate allocates less than both stocks in all pairs for
each raw and compressed operation. Elapsed wins 4/5 and 5/5
for raw reader/prefix and 5/5 and 4/5 compressed; these are
method samples, not signed throughput or whole-store p95.
MA3580 qualifies default background prefix only.
