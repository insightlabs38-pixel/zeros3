# MA868: direct stored-head SST parse saves allocation after the duplicate parse is gone
MA866 parse-once is the control. Native tests used three admitted fixtures, nine interleaved rounds and four modes (1,728 exact reads total). The original Pebble v7 eligibility refusal is separately preserved. Head-only encounters the already verified immutable prefix and consumes existing digest members, with an incumbent fallback when unsuccessful. The experiment counted the fast path on every expected range so it cannot silently win or lose via fallback.

| Fixture | Head only CPU / B | Trailer scratch only CPU / B | Both CPU / B |
|---|---:|---:|---:|
| small LZ4HC | .884 / .945 | 1.187 / .935 | .891 / .974 |
| wide raw | .991 / .805 | .975 / .966 | 1.030 / .779 |
| wide Snappy | .825 / .801 | .976 / .972 | .857 / .774 |

Head-only wide allocation gains repeated across both codecs (~20%), but its CPU case is not robust enough for a broad speed claim: 5/9 raw and 6/9 Snappy pair wins. Trailer scratch alone is held because its CPU worsened on the LZ4HC control. The combined arm spends CPU on raw to buy just a few additional percent of bytes. Before any clean head-only patch, test actual source-history-derived tables and repeat on an unrelated native format guard. No release candidate from this screen.
