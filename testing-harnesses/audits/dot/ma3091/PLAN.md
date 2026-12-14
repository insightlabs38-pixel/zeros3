# MA3091 · Bulk DELETE response allocation independent of the queue

The direct XML encoder starts at 512 bytes although a legitimate bulk
response can echo 1,000 long keys. Test one raw-length reservation
without changing the escaping or single-write path. Independently
pre-size success/error rows using actual final mutation results,
including quiet and unsupported-version requests, then test both.

Compare against exact stock signed responses and encoding/xml's own
escape oracle, with small/large, long path, mixed-error, quiet-empty
and unchanged A/A controls. Report response allocations and per-request
measurement only; no temporary storage or throughput assumptions.
