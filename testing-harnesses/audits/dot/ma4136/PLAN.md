# MA4136: the serving cost of a real eligible ZN7 adoption

Use the same rows, stores and unforced mixed policy that produced the
held MA4106 footprint result. Check each of three versions independently,
including the actual container when it belongs to a historical version.
Compare CDC, mixed with ZN7 disabled, and normal mixed, with 4 KiB,
128 KiB, 512 KiB and whole reads, exact signed current and direct
verified historical bytes. Independently report requests and amount
actually returned by backing pack file reads and verified loose-file
loads. The local counters are experiment-only; they count application
file traffic, not device I/O, and exclude all benchmark wall-time
claims. No caches, proof steps, readahead policy or defaults changed.
