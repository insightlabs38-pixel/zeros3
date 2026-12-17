# MA4740: offload cohort work only when used

Replace unconditional cohort-string formatting by per-root lazy
construction on the first qualifying cold insertion. Separately
test omitting the cohort observer when the online arrival-based
hold mode discards all cohorts anyway. Exact stock observations,
ordered group bytes/IDs, hold count/deadline, and metadata residency
must match; compare offline and online on the same persisted fixture
with narrow and wider roots plus two stock controls. A new signed
and crash test would still be needed for any promoted patch.
