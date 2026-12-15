# MA3800: request-local executable replay scratch
Native executable range reconstruction freshly allocates raw gaps, pointers,
code windows and function-table windows. Test a single lazily grown scratch
slice per request, retaining neither it nor decoded bytes in the cache.
Preserve the old windows, readers, validation, write order and short-write
behavior exactly. Compare an exact-size reuse lane and stock, without using
a pool or changing the producer. Record allocations and actual ReaderAt call
geometry; large compiler whole/partial, ordinary PE and sparse ranges are
separate controls. Ordinary/race require exact output, read order, an injected
read failure, and independent request scratch. No signed throughput claim.
