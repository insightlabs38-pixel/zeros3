# Raw stage-forecast gate

Do not change engine policy or public dry-run fields. For successful offline
same-tier raw repack, compare the existing cheap estimate with (a) index-only
logical/output bounds assuming no outside copies are usable, and (b) a
replay of the verified outside-copy probe plus per-tier logical packing.
Record synced staging file length and ext4 allocated blocks independently;
verify exact bytes after reopen. Fixture shapes include source compression
and separately enabled outside copies. No capacity claim for compression,
reconstruction ordering, format migration, salvage/quarantine or other
writers.

Why removing entries cannot increase this raw pack count: match each
greedy threshold crossing in the surviving subsequence to the first
possible crossing in the original sequence. By induction the jth original
crossing comes no later than the jth surviving crossing. If there are
fewer full groups after filtering, a single tail cannot overtake the
original count. If the counts of full groups are equal, the surviving tail
can only have less weight. With no full group, any nonempty tail is one
pack in carry. The finite check stress-tests that argument, not the physical
record reader. Raw v1/v2 framing gives a logical-byte bound; allocation
block counts and filesystem metadata are not covered by it.
