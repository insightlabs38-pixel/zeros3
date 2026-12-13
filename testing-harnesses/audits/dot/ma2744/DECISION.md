# Authority record-group append bookkeeping

Compare current buffer growth, capacity hints from validated frame
lengths, reuse only after the actual writer and index consumer return,
and their composition. Keep the parsing loop/window/deletion and
durability semantics unchanged. Measure true appends and fsyncs in
one executable with balanced order, including an oversized first
record, variable record widths, group transitions, and a batch of
tombstones. Every group file/hash, exact record or tomb on reopen
and relevant counters must match. This low-level record fixture
does not claim S3 payload throughput; any portable patch separately
qualifies B9's real object lifecycle and race coverage.
