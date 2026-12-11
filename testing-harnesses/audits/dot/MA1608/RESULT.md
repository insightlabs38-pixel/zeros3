# MA1608: bounded part-number ordering vs sorting every candidate

DF73/74. Actual ListPartsPage and signed XML handlers, with
synthetic legal live part maps to exercise the 10,000-part domain.
Compare incumbent sort, fixed 157-word occupancy bitset, and
direct integer scan. Seven cohorts, six interleaved sets of
36 timed calls, 126 exact signed pages; same order, part entries,
truncated flags and next markers.

| Page scenario | Bitset median paired CPU / stock | Direct scan CPU / stock |
|---|---:|---:|
| 10k dense, first 1,000 | .137 | .014 |
| 10k dense, later 250 | .456 | .016 |
| 10k dense, first 16 | .130 | .001 |
| ~527 sparse, first 64 | .300 | .433 |
| ~527 sparse, late 16 | .877 | .585 |
| 15 sparse parts | 1.058 | 56.274 |

Dense first-page allocated bytes (36 calls) 3.24 MB -> 0.295 MB
because the bitset is bounded scratch and the output covers
one page. The unguarded direct scan assumes the supported
domain, so do not promote it outright. Test a short probe that
only succeeds when an extra in-domain part proves truncation;
fallback must preserve the incumbent map ordering for other cases.
