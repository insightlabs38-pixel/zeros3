# LR800: Natural release coverage for guarded alignment

Test groups independently before deciding whether to change the
interleaving. The candidate admits only two-member groups of 128–8,192
references, with at least 5% excess stock reads over distinct digests,
at most 131,072 match pairs, no additional read calls, and at least
10% lower indexed stored-byte cost. The bounded local digest map
keeps a small group independent of global table size.

| Native fixture | Roots / groups | Selected at 1, 8 and 64 MiB |
|---|---:|---|
| Two original CMake and two original curl release tars | 4 / 2 | none |
| 100 largest eligible common CMake member paths, two versions each | 200 / 100 | none |
| Controlled reordered CMake pair plus independent original curl pair | 4 / 2 | one each |

At 64 MiB the controlled mixed window reduced read calls from
2,335 to 1,799 and indexed stored bytes from 312.68 to 233.03 MB.
The curl group's stock schedule remained unchanged. Concatenating
stock group schedules reproduced the original whole-window fresh
read order at all tested budgets; the selected alternative verified
the original CMake object hashes. All three normal lanes passed; the
controlled selected path also passed under race.

The ordinary tars missed the pressure gate; the member pairs were
too short to consider. Do not enable a default reorder based on the
control. Indexed stored bytes are not observed disk I/O, and this
screen does not measure whole-verify throughput.
