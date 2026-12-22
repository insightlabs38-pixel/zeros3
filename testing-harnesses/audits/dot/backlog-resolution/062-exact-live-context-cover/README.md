# DF51-I2: exact repeated-window coalescing in live dictionary coverage

Independent patch against DF135 owner `6a8f18084021014b79f5b379c56c77554baa746e`, pristine engine `09f279f0e8ef237400e423185b922abaf96ff9e2`, candidate `d5e96f4d93c8119d839c77472be4dbb83e426fdb`. The carried dictionary is accepted only if every byte is covered by actual live records or a proven joint. No criterion, coverage semantics, stored bytes, or mutex boundary changes.

The stock feed appends every matching context position each time a record repeats a window, even though a position only changes coverage on its first occurrence. The candidate lazily constructs a per-feed bitset when an exact repeated context window has multiple positions. On later encounters it skips a completed scan only after comparing the representative window bytes exactly; a different hash-colliding window still visits the relevant candidates. Unique matches do not allocate the bitset unless the same record also contains a duplicate-position match. The per-feed scratch is private; shared hit and byte state are still merged under the same lock.

## Native leaf experiment

Eight original public Loghub files from [pinned Loghub revision dd61d095](https://github.com/logpai/loghub/tree/dd61d0952749ee7963bde24220d1be5ede023033), training context with the native `coverPackDict` on alternating 16 KiB blocks and feeding the held-out blocks. Five paired, interleaved trials per file; exact stock reference loop on the same native data structure. Compared every hit bit, covered byte, uncovered count, head, tail and completed coverage decision, not just verdict.

| File | Median stock → candidate ms | Allocated bytes stock → candidate |
|---|---:|---:|
| Apache | 54.196 → 2.198 | 52,889,520 → 716,720 |
| HDFS | 13.414 → 2.956 | 18,171,952 → 806,960 |
| BGL | 9.877 → 2.134 | 10,694,544 → 318,864 |
| Hadoop | 49.266 → 5.255 | 53,583,552 → 1,613,392 |
| Linux | 10.101 → 1.578 | 12,625,520 → 448,240 |
| OpenSSH | 22.516 → 3.114 | 27,899,504 → 798,320 |
| Spark | 20.374 → 2.644 | 23,801,616 → 859,920 |
| Zookeeper | 25.342 → 3.211 | 33,790,000 → 682,800 |
| Repetitive control | 9.476 → 0.567 | 10,577,936 → 50,352 |
| Random control | 0.337 → 0.202 | 80 → 80 |

No entire repack or full-store throughput claim. Actual normal and retire-all carry/coverage/trial reuse qualification passes existing native checks, including deleted-only coverage refusal. Concurrent 48-case randomized comparison against the sequential stock loop checks exact hit/coverage state and verdict; insertion order of concurrent record ends is intentionally not tested as an invariant.

## Reproduce

Apply [changes.patch](changes.patch) to the exact owner; copy the test in code beside the engine. Place exact-hashed Apache/HDFS 2k logs under data and the remaining six under hold-data. The Loghub root has directories named for each corpus with corresponding 2k log files. The actual hashes and paired raw results are under raw. Run `ZEROS3_COVER62_DATA=/absolute/path/to/corpora go test -v -run '^TestBacklogCover62$'`; the test also runs synthetic controls if the data variable is omitted. Focused root checks: `go test -v -run '^(TestBacklogCover62Concurrent|TestDF47CtxCover|TestDF47PlainCarry|TestDF47RawCarry|TestDF47PresetKeep|TestDF47KeepRefusedForDeletedBytes|TestDF51TrialReuseExact)$'`; repeat with `ZEROS3_G1_RETIRE_ALL=1`. Independent byte-identical patch replay and targeted concurrent race-instrumented check passed. The next useful check would be total maintenance CPU on already-qualified carry-heavy corpora rather than extrapolating the leaf speedup.
