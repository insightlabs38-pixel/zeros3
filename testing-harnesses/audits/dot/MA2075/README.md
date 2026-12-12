# MA2075: remove pool-state noise from the replay-key experiment
Same actual compact replay and history equality controls as MA2073,
but drain both Go pool generations with two collections before each
timed arm. This is deliberately cold and is not a warm service test.
The previous apparent double-digit allocator win does not survive.

With adjacent overwrites, the guarded memo saved exactly 2,816 B in
each curl pair and 1,664 B in each zstd pair (medians about 0.18% and
0.15% of complete reopen allocations). Unique and interleaved keys
were flat. Zstd CPU medians were about 7–12% higher with the probe;
curl was near parity. Full current bytes and archived metadata agreed.
Do not add the replay-key memo. The microbenchmark's clustered wins
do not make a useful general native reopen optimization.
