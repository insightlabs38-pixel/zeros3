# MA3116 · Qualify checked point lookup of archived versions

MA3108 matched 5,400 real persisted point lookups and three restored
objects, with 512-version probes much cheaper in CPU and allocation.
Qualify only its full checked projection of one selected persisted
row. Keep the current lock and overlay behavior; MA3110's separate
pinned-generation experiment is not included.

Verify exact selected fields/runtime errors, duplicate ID precedence,
corrupt trailing row refusal, signed retained-version descriptors,
known restoration/recovery/negative tests, both Linux builds, and
exact reapplication. No new durable index, storage format, or default
beyond replacing unnecessary materialization in the same operation.
