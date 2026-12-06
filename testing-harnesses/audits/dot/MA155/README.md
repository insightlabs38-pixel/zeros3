# MA155: exact reuse within cold dictionary trials

DF33's selector allocates an LZRC matcher per candidate and discards
every probe output. It also prices a second no-dictionary baseline
when the legacy candidate is absent, although no one reads that slot.

Separately tested: reuse only ephemeral trial output, skip the unused
baseline, reuse the serial dictionary constructor (but not its returned
bytes), and pool the scorers within each selection call. Selected all
four. No adaptive policy, persistent cache, probe order, score, winner,
or stored bytes changed. Constructor and scorers never share an encoder.

| Fixture | Baseline allocation | Selected, 1–4 workers |
|---|---:|---:|
| Real logs, 12 KiB winner | 35.42 MB | 27.00–27.04 MB |
| 4 KiB records, legacy absent | 12.61 MB | 8.98 MB |
| Mixed public logs, ELF, SQLite, pixels, 32 KiB winner | 55.67 MB | 35.56–42.33 MB |
| Uniform noise, no probe admitted | 40 B | 40 B |

Six rotated comparisons per worker limit and fixture. Paired selection
time was 0.85–0.93× logs, 0.64–0.72× legacy absent, and 0.89–1.02×
wide mixed. These are selector costs, not pack-write or RSS claims.
All scores and deep-equal winner structures matched. Three fully
verified staged pack artifacts (including two dictionaries plus their
copies) were byte-for-byte identical. A separate test reused the same
match finder across wide, short, and absent dictionaries and both
successful and over-limit blocks.

The score workspace is local to one invocation. It can keep the largest
window observed by each worker until that selection returns; the pool
does not widen the existing concurrency. Repeated reads were measured
separately and not changed. See TESTING.md and IDEAS-APPEND.md.
