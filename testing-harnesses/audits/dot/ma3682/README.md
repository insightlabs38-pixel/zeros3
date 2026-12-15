# MA3682: exact slim directory parsing, modest cold gain

The same skeleton parser checks headers, tables, canonical
padding, unit counts and suffixes. ZIP directory validation
doesn't keep decoded block/unit tables it cannot use. An
independent arm sizes a long encoded unit-slice once.

Per 12 uncached directory parses, both variants together:
Pydantic Core allocations 2.618 → 2.304 MB (12%); SQLGlot
1.805 → 1.673 MB (7%). Timing 1.18–1.29 → 1.10 ms on
Pydantic (3/5 pairs beat both stocks) and 0.67–0.75 →
0.65 ms on SQLGlot (5/5). Warm directory retrieval
allocations were unchanged and timing near the noise floor.
This does not price signed serving, warm replays, or disk.

Both real fixtures matched all range bytes. A total of 306
summary comparisons per lane matched valid/truncated/trailing
inputs and exact error strings. Ordinary and race passed.
Hold the full parser refactor from a default for now: the
cold-only saving is modest. The separate build/benchmark
phases ran successfully with byte-attested executables.
