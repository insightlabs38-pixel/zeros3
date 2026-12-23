# 208: only stream pack body digests when a coded record appears early

**Accepted independent native patch**, successor to held 205. Owner exact DF143 f668c49236441474132e17cf0bc7d65d3a42db9d, base engine 3d05fc612d4e227357a8d0bd4158ee6c2b34d80a, candidate/replay 80705fd62cd2f45ac1720df57a96cabff5fa9b79.

DF130-I1 seeks avoiding the fallback body read of a rooted builder when it ultimately contains compressed records. This change retains both existing pack identity formats. Before the first writer buffer is submitted, a genuinely coded record can start the ordinary body hash, including all buffered prefix bytes. Once any buffer has left the producer, the existing complete file-readback fallback still applies. All-raw packs do not start a hash. Writer ownership/goroutine lifetime, all write and fsync errors, existing full pack publication proof, and record-level decoded verification are unchanged. No new index or format.

Actual native store and 16MiB pack fixtures: real CLDR, genuine gzip (only first record coded), mixed, no-compressor raw, compressor-enabled synthetic random all-raw, and a 4MiB incompressible prefix then real text (first coded record at 64). 48 native interleaved lanes, two rounds per engine; every mode has exactly one identical full pack SHA and pack ID across stock, candidate, serial and race tests. Every pack receives native full-file verification, ordinary publication, and byte-exact CAS read of every record. Actual early-coded packed records streamed, both raw cases and late case did not.

| Workload | Stock Finish ms | Candidate Finish ms | Stock overall ms | Candidate overall ms | Stock CPU ms | Candidate CPU ms |
|---|---:|---:|---:|---:|---:|---:|
| text | 1.376 | 0.186 | 100.13 | 97.62 | 101.57 | 100.07 |
| gzip first coded | 14.556 | 0.235 | 51.92 | 37.30 | 58.87 | 53.56 |
| mixed | 12.794 | 0.208 | 96.90 | 78.79 | 104.10 | 89.93 |
| no compressor raw | 0.540 | 0.297 | 15.86 | 16.64 | 25.63 | 25.48 |
| compressor all raw | 0.168 | 0.209 | 24.84 | 26.35 | 31.05 | 33.80 |
| late coded | 5.112 | 5.579 | 90.96 | 82.72 | 93.73 | 85.20 |

The important robust benefit is eliminating the 1.2–14ms synchronous final digest stall for these early-coded paths. Raw and late fallback are the original path, no redundant streamed hash (which caused the +38% CPU control in 205). Host scheduling outliers recorded in both mixed and raw timing; don't claim a universal throughput win. Four single-CPU stock and candidate controls pass, five candidate asynchronous race lanes pass, exact producer identity and source replay pass. Standalone focused tests do not establish strict retire-all or full test coverage.

Reproduce with exact owner source, native.patch, provided fixture and ZEROS3_LZRC131_ROOT for real CLDR and gzip source files. Run TestBacklogPack205Digest (fixture retained name to compare with 205), single-CPU selected controls and -race selected controls. Raw logs record first_coded and streamed flags. Do not stack held 205 with this replacement.
