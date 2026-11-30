# DF11 · Price exact archive reconstruction

The useful low-cost decision was to retain original dynamic Huffman headers
at existing restarts. Both fresh histories confirmed substantially less
sparse-read CPU for 4,096 additional allocated bytes per retained history.
An opt-in writer now supports explicit headers and independently supports
pricing candidate-search work when choosing an existing predictor profile.
Existing archive readers accept both. The compressed wire object and
production defaults are preserved.

## Native confirmation

Each value below is the aggregate allocated bytes for both visible versions,
followed by signed warm CPU in milliseconds per request across two runs.
Each run redownloaded and hashed its pinned inputs, the second in reverse
family and lane order. The archive incumbent uses DF10 bucket replay and
its faster sequential whole schedule, as do the variants. Fractional ranges
are minima and maxima of the two run means.

| History and lane | Allocated B | 4 KiB CPU | 64 KiB CPU | Whole CPU |
| --- | ---: | ---: | ---: | ---: |
| GDBM incumbent archive | 1,630,208 | 23.7–24.2 | 37.1–38.5 | 317.4–333.6 |
| GDBM explicit headers | 1,634,304 | 7.1–7.2 | 21.5–22.3 | 288.4–298.1 |
| GDBM joint 1,024 | 1,634,304 | 7.4–7.6 | 20.5–21.4 | 328.0–332.6 |
| GDBM joint 256 | 1,695,744 | 6.5–6.7 | 18.8–19.4 | 283.7–287.9 |
| geosphere incumbent archive | 1,105,920 | 7.8–8.0 | 15.6–15.7 | 73.1–81.2 |
| geosphere explicit headers | 1,110,016 | 2.6–3.3 | 8.3–9.6 | 71.5–85.9 |
| geosphere joint 1,024 | 1,114,112 | 2.9–3.1 | 8.3–10.1 | 71.6–80.0 |
| geosphere joint 256 | 1,126,400 | 2.7–3.3 | 7.3–8.0 | 61.1–65.9 |

Explicit headers cut the 4 KiB plaintext rebuilt per request from 453,064
to 192,229 B on GDBM and from 278,552 to 201,576 B on geosphere.
Signed GDBM cold 4 KiB median fell from 22–48 to about 13 ms. The geosphere
range was approximately 4.5–4.6 to 2.6–3.7 ms. All 324 per-request eviction
probes across the two confirmations reported zero resident targeted payload
pages after eviction. The OS, journal, and code remained resident.

The quarter-budget header selector benefited isolated sparse reads, but on
these pairs selected and explicit both consumed the same additional block.
GDBM mixed-process CPU also fell under explicit or joint 256 with four
distinct clients. For GDBM and geosphere, the corresponding mixed 4 KiB
p95 sometimes rose despite lower medians. The mixed panel has 24 such
samples per lane and should not be treated as a service QoS guarantee.
Whole-read peak sampled heap above the pre-panel heap was roughly 36–46 MiB
on GDBM and 20–28 MiB on geosphere for incumbent and explicit. No independent
memory advantage was established.

On GDBM, mixed native planning reached 2,060,288 B and 2.3–2.8 ms 4 KiB CPU,
relative GF7 reached 2,064,384 B and 2.1–2.3 ms, and full CDC reached
2,342,912 B and under 0.4 ms. geosphere mixed reached 1,204,224 B and
0.5–0.7 ms, relative GF7 1,474,560 B and about 1.1 ms, and CDC 1,638,400 B
and about 0.3 ms. The exact archive additions occupy the small-storage
end of a wider storage/access frontier.

## Conditional information and compute

Re-encoding the unchanged profile produced the exact original unit bytes
in the matched comparisons. On frozen restart samples the sum of negative
log probabilities and the byte counts were as follows.

| History | Sampled tokens | Original bits/token and B | Cheap-profile bits/token and B | Zero candidates bits/token and B |
| --- | ---: | ---: | ---: | ---: |
| GDBM | 52,797 | 0.445 / 2,957 | 0.920 / 6,096 | 10.803 / 71,320 |
| geosphere | 140,030 | 0.148 / 2,614 | 0.455 / 7,987 | 3.264 / 57,151 |

These are conditional cross-entropies of the tested adaptive model,
including its coded escape and selector decisions. They do not constitute
a format-independent lower bound. The separation between those bit counts
and the serialized bytes includes unit headers and arithmetic framing.
Zero candidate enumeration was an analysis control with incompatible
conditioning and was never published.

At the 256 exchange rate nominal candidate work fell from 66.0 to 40.9
million on GDBM and from 12.2 to 4.3 million on geosphere. The corresponding
matched serialized stream grew from 39,641 to 99,107 bytes and 7,001 to
22,597 bytes. This choice improved whole CPU across both independent
runs, at a higher storage price than explicit only. At 1,024 the GDBM
mode lost most of that whole-read benefit. The operational work count is
a repeatable selection proxy, while actual CPU also includes plaintext
reads, predictor initialization, code execution and storage access.

Native whole-history rebuilding at 1,024 with explicit headers took
16.7 s of process CPU for GDBM and 6.1–6.2 s for geosphere, including
candidate generation and placement. The rebuilt GDBM used 1,638,400 B
and the geosphere history used 1,110,016 B. Measured opening and parsing
of the native selected root's index took 0.14–0.18 ms in run A.
The native planner may choose different roots from the matched latest
version rewrite and this comparison is reported separately. Development
on Lua and libiconv independently exposed the same main header effect.
The residual work score remains suitable for opt-in throughput studies
and carries no automatic deployment recommendation.

## Integration

Set `ZEROS3_ARCHIVE_EXPLICIT_HEADERS=1` during archive creation to retain
exact dynamic headers. `ZEROS3_ARCHIVE_WORK_PRICE` accepts a positive
decimal integer up to 31 bits and explores which existing predictor to
serialize per unit, minimizing bytes times the price plus predictor work.
Lower values favor less search. The two switches are independent. Decoder,
proof, retirement and pack formats remain compatible, and no persistent
read or reconstruction cache is introduced.

The independent panels checked 2,388 exact signed responses, including
324 cold probes. An external DF10 binary read the joint 1,024 and native
rebuilt stores. The focused race regression exercises production knob
activation and DF10 exact reconstruction schedules. Reproduction,
frozen pins, and raw CPU, heap, latency, concurrency and allocation
evidence follow. [Instructions](REPRODUCE.md) · [Raw evidence](raw/)
