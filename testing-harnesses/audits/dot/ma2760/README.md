# MA2760: no-victim sort shortcut fails rewrite gate

Start from the already sealed MA2754 all-live guard. The candidate
prechecks whether any group is eligible, skips sequence sorting
only if there are zero victims, and uses the original sorted
path otherwise. All 36 native runs match group reports. The
24 rewrite runs also match reopened records and final file
fingerprints; the 12 healthy runs verify unchanged no-op reports.

The 384-group real no-op case is cheaper: ~271 KB→6.7 KB allocation
and held selection 0.126×; five of six wall pairs favor the shortcut.
Sparse rewriting is inconclusive (1.017× paired elapsed).
But dense rewriting is slower in all six elapsed pairs, with
median paired elapsed 1.090× and CPU 1.102×. The selection itself
is not materially different when a rewrite is present. Do not
promote the shortcut: leave the qualified MA2754 guard unchanged.
The benchmark concerns real native grouped compaction, not full
store throughput. Preserve the exact diagnostic and raw results.
