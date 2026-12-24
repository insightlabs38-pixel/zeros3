# DF165 held-out plan, written before the first held-out read

Engine blob cfb8727c024f5caccbb971e0d78d162beb94dc37 against the pin's 24ce0cc20ce24b858abfdddd02d7885196651f6f. Stores: corpora.tsv set `held` (17 releases of 5 packages, chosen before
any measurement), packs of 64 MiB (default) and 2 MiB. Traces: all seven of the lab, seed 11 (development used 1), two phases with a restart
between them, disk cache 16 and 32 MiB, page cache 4 MiB, 10 ms round trip, 400 Mbit/s. Arms: pin, new, pin again (A/A) at 32 MiB.
Then TestDF165Life with and without cleaning prices, 64 MiB cache.
Expected: GETs of both phases together at most 1.05 of the pin in every row and below 0.9 as geometric mean; pages written at most 0.8;
allocation never above the bound; every byte equal; after a rewrite at most a tenth of the pin's GETs, and maintenance within 5% of its GETs.
