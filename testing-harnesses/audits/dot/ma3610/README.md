# MA3610: avoid copying unselected archive pointer rows
For the internal read-only plan, borrow a capped sequence-
ordered prefix; on a backward clock choose just the matching
pointers in their existing sequence order. Malordered
sequence still sorts a copy. Exact result and unchanged
source rows normal/race, plus actual prune of 80 rows and
15 retained after reopen, current object unchanged.

At 65,536 rows, stock allocates 6.291 MB across twelve
method calls. Candidate count-only, monotone or no-match
fixtures allocate effectively zero; sparse 0.037 MB;
clock-step 2.654 MB; unordered same 6.291 MB. Count-only
method 3.05–3.08 ms to 1.80 ms. Clock-step, rare selects and
unordered elapsed mixed. No physical allocation/reclaim or
end-to-end maintenance wall claim. MA3620 qualifies clean.
