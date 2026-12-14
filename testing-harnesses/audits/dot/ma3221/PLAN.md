# MA3221: Bounded journal grouping for actual expiry work

Complement the negative idle memo. When expiry has real work, compare
the stock serial aborts to groups of at most 16 existing journal abort
frames, on the real local expiry path. Recheck each exact upload ID
under the established publication lock, never retire another same-key
session, and release the reader lock while waiting for durability.
The result must survive journal reopen in both formats. Inject a short
write and assert exact replay after a failed group; stop at the fixed
pass cap and check pre-cancellation. Groups are an experiment, not new
journal records or a claim of atomic legacy crash replay.
