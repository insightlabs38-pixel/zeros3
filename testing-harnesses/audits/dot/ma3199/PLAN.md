# MA3199 · Upper-bound full cache packing with inflater reuse fixed

Test direct immutable pack lookup for every actual warm plan-cache
frame, rather than just tiny D/E. Keep MA3195's qualified decoder fixed
in both layout arms. Three authentic release scopes; use six
permutations including an identical loose graph arm, count real
packed hits, match graph outputs and all native hit totals, and
verify again with race. This is an upper-bound read evaluation of
a read-only shadow. It does not implement cache pruning, replacement
or per-entry recency, and does not select a default based on reads.
