# MA542: one less object allocation on immutable HEAD hits, held at audit scope

Exact tested source 6cdf4e4a06157182a2dc0b6c1d515dea5cf1ab8e42afb87b222ec48be3e4fddd. The existing patch and the corrected fixture are reusable. No engine change selected.

| Real filename corpus, signed immutable HEAD | Stock | Caller-owned slot |
|---|---:|---:|
| curl per hit | 3,781 B, 75 allocs | 3,685 B, 74 allocs |
| nginx per hit | 3,869 B, 77 allocs | 3,773 B, 76 allocs |

The reduction reproduced for both pinnable logical CPUs. No allocation changed on misses or overlay hits. 589,824 verified timed requests per panel, 1,769,472 total across the unpinned run and two pinned runs. Verified expected statuses, headers and absence of HEAD bodies; 304/412 controls were outside timed loops. No cold page reads or network timing. The initial *test harness* lacked the HTTP request target used by the normal signature check; corrected origin-form RequestURI before collecting valid evidence. Auth code unchanged.

The unpinned nginx miss control appeared about 10% slower; pinned results did not reproduce it consistently. Other pinned lanes still had outliers on both the experimental and alias arms (curl hit +54% in one candidate mirror; curl overlay baseline alias +73% in another). On this host the CPU gate does not support an unqualified improvement or no-regression claim. No added loopback/race claim for this candidate; keep the measured patch rather than compose it.

See [matched original panel](summary.tsv), [pin 0](pin-0.tsv), [pin 1](pin-1.tsv), and raw receipts (base64 then gzip). Use direct signed dispatcher only for this allocation claim.
