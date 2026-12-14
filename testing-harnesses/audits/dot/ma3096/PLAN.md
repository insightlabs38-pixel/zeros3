# MA3096 · Qualify exact publication record-roster reservation

MA3092 found that counting a batch's prepared segment records and
reserving the publication-unit slot saved seven to nine descriptor
allocations on wider batches. Count only records already accepted
by the root group, preallocate that private roster, and append the
existing unit into its reserved slot. Keep record order, layer
ownership, segment bytes, unit authentication and durability unchanged.

Require a real concurrent, fenced publication test with exact journal
frame ranges, multiple members in at least one authenticated unit,
and exact reopened payloads after seal. Keep existing split/txn barrier,
write failure, panic recovery and grouped root tests, producer identity,
race and both Linux builds. No end-to-end throughput claim from the
descriptor benchmark alone.
