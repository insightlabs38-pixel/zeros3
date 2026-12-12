# MA1914: Batched exact rows complement the monotone retirement cursor

DF79; copy complete 32 KiB-bounded catalog row slabs once, still visiting
each row and exact retired ordinal. Four rotated repeats on four native
catalogs, all row bytes, live-table entries, retirement and
reactivation outputs identical. Prior generations remain verified by
their existing independent checks. No wire or visibility change.

| Shape | CPU ms: stock / cursor / batch / both |
|---|---:|
| None (32,768 rows) | 4.88 / 5.26 / 3.54 / 3.54 |
| Sparse (131,072) | 24.27 / 18.74 / 22.46 / 17.09 |
| Dense striped (131,072) | 18.74 / 15.97 / 19.85 / 12.52 |
| Dense clustered (131,072) | 18.33 / 17.16 / 16.00 / 11.55 |

The combined effect repeated across the three nonempty shapes; neither
component dominated all lanes alone. Stock remains unmodified except a
test-only dispatch. These measurements cover complete catalog reuse,
not payload sketch generation or a full maintenance operation.
