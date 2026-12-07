# MA547: price the structural namespace pass during actual checkpoint validation

Measure two real release-name corpora stored through actual namespace writes across two test buckets, including retained histories. Consolidate and reopen with a true immutable V4 object and history table. Observational only: native key/suffix byte counts, warm in-memory structural validation vs row payload validation, and actual complete generation check with CRC, read and worker overhead. Do not add separate cycle counts as if they were measured simultaneous performance; warm local method only.

If structure is a material share (target at least one fifth of real check CPU across both fixtures), investigate avoiding an extra full previous-key copy. Any candidate must retain CRC, sorted order, bucket-separator presence, first/next page validation, all restart checks and payload verification. Do not trade integrity for warm point results or change wire bytes.
