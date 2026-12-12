# MA2134: signed ranges with a newly appended authority record

A native writer durably publishes; a distinct shared reader then
serves a signed 4 KiB range from that record. Verify the reader
indexed the new group end, served the actual authority route,
and returned exact bytes. Compare against the no-append control
in the same binary. Exact total is 672 measured signed responses.

| Group at setup | Stock per signed request after append | Candidate | Paired CPU ratio |
|---|---:|---:|---:|
| 9,224 B | 323,825 B allocated | 42,979 B | .543 |
| 483,729 B | 1,443,831 B allocated | 44,449 B | .147 |

All seven pairs cut dirty-request allocation and CPU at both
sizes. Stable requests allocate about 39.5 KB with either mode;
timing on the stable controls is mixed. These dirty arms deliberately
observe an append on every request. MA2136 measures lower append
frequencies separately. No hardware or general read-throughput claim.
