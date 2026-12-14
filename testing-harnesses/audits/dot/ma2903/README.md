# MA2903 · Authority append can borrow a privately owned first frame

Actual ext4 DF91 publish/retire runs reproduced exact group bytes,
128 exact signed requests and deep verify. Borrowing a capacity-
clipped first frame through synchronous write/fsync removed roughly
one allocation per single-record append (2.3% allocated bytes for the
full publish lane, all seven pairs). Median publish CPU was 0.814×
(5/7); wall was 0.947× (4/7). For 64-record retirement, allocation
barely changed and timing wins were mixed (4/7).
 
Keep as a small allocation candidate, not a general fsync speedup.
No checksum, locks, hooks, error handling, or sync decisions were
removed. This is not yet the race/build-qualified patch.
Reproduce with `bash ma2903/run.sh`.
