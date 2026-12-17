# LR1194: guaranteed warm codec control, not a production pool change

The LR1190 disjoint case did not retain the repeated-key pacing win.
Its forced GC can evict an otherwise reusable gzip writer. Under the
same disjoint payload, signed HTTP/2 transport, and pacing, compare
raw known-length controls, raw without length, the original pool
(count actual New calls), and a writer retained for the entire
single-client experiment. Check exact decoded bytes and inherited
reader byte-limit refusal. Do not generalize this retained, serialized
test writer to a concurrently shared production writer or admit any
new protocol mode.
