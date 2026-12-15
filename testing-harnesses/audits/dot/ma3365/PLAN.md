# MA3365: does one very wide exact key warrant count-only planning?

MA3362 deliberately leaves the exact-key lookup as it was.
A protected key with thousands of historical versions still
decodes them all. Before changing this, price exact point
lookups (32, 512 and 4,096 history rows) after a real published
generation reopen. Compare overlay/tombstoned keys, absent
keys, fully protected and one-selected controls.

Prefer a validated count from the same point payload.
Do not convert the exact-key path to a broad iterator: it can
touch a later page and change lock lifetime or observed errors.
Retain overlay precedence, late failure reporting, both
legacy/compact encodings and exact counts. Avoid changing
every histFind caller merely to optimize protected pruning.
Start only after MA3362 is sealed, and preserve a negative
result if the special case adds complexity without a
material whole-plan benefit.
