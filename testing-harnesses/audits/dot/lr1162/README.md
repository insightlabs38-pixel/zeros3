# LR1162: bounded snapshot lookahead references

Current restore launches at most width preparations and clears
each completed entry pointer, but its index is sized to the
whole snapshot. Only the current member and the trailing
already-issued witness are read. Test exact identities with a
width-sized nullable queue: after consuming k the slot can be
reused for k+width, and the active witness sits immediately
before the current slot in the ring. Stop asking for a witness
when fewer than width entries remain. For width 1 preserve the
existing no-ahead behavior.

Hosted model matched all descriptor/witness positions across
18,705 (count,width) pairs and 1,197,120 entries including empty
snapshot, width larger than count, and wraparounds. It models
reference identity and issuance only, not goroutines, networking,
faults or replay. With eight slots and a million entries, the
pointer index's logical capacity is 64 bytes rather than 8 MB on
64-bit Go; this is not a total heap or process RSS prediction.
Existing DF89/100/121 live restore and witness tests remain the
gate before any recommendation.
