# MA3214: Signed LIST during real part replacement

Seeded a live 10,000-entry namespace from one genuine physical part.
Then 36 interleaved warm loopback traces ran 864 exact signed LISTs
and 1,512 genuine signed part replacements in total. Each write alternated
payloads and checked the exact response ETag plus the final stored ETag.
Every LIST returned the exact stock XML and first 32 parts. The race
lane added 288 exact LISTs and 504 writes. The earlier MA3211 module
tests are separate; the roster in this timing experiment was synthetic.

| LIST arrival | Stock / candidate / duplicate median client p95 | Candidate below both |
| --- | --- | --- |
| 3 ms | 1.75 / 0.85 / 2.58 ms | 6/6 |
| 9 ms | 1.80 / 1.36 / 2.74 ms | 4/6 |

At 3 ms, scheduled LIST p95 was 2.27 / 1.34 / 3.35 ms and client
PUT p95 1.52 / 0.72 / 1.71 ms; candidate below both controls in all
six pairs. At 9 ms there was no consistent PUT benefit. Report
medians of per-trace p95s; duplicate-stock spread and an arrival
overrun are visible rather than discarded. This verifies a signed
benefit at the denser offered load on this workload, not WAN behavior
or durable recovery of the synthetic roster.
