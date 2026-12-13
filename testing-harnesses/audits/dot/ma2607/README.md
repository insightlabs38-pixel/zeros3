# MA2607: prospectively enforce DF88 whole-proof plan windows

The final engine flushes a whole proof group only after adding it.
A small earlier group can then share a single oversized plan with
an already-oversize group, and two ordinary groups can exceed the
stated reference charge. Admit the next complete group before
building the plan. Keep group locality, order and SHA computation.
One indivisible large sharing group is explicitly permitted alone.
Qualify exact split boundaries and the actual owner deep-corruption
checks; this does not bound other still-global verification data.

Four focused and four race groups passed including exact
owner whole-proof schedules, between-read damage, and
fresh scratch read checks. The 30- and 135-reference
groups run alone against smaller caps; ordinary groups
never cross the cap. With a cap of 300 the complete set
stays in one window. This preserves a hard boundary for
the reference model, not a total process memory guarantee.
