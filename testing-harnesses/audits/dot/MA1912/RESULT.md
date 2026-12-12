# MA1912: Factored low-level hash arithmetic is exact, but its table is mixed

Held-out SSA source, one runtime processor, four rotated repeats, with
actual authenticated-reader proofs and short/partial cases. All
windows and bottom-k values match. Compare sieve-only, published
four chains, factored single multiplication, factored table single,
and factored table in four chains.

| Lane | CPU/call in the five arms |
|---|---:|
| ~1 MiB archive | 3.41 / 2.92 / 3.15 / 2.98 / 2.80 ms |
| Repetitive | 11.53 / 10.82 / 11.28 / 11.37 / 11.67 ms |
| 4,151-byte input | 14.78 / 12.54 / 13.66 / 13.98 / 11.87 µs |

The 2 KiB table with four chains sped the authentic case ~4% but
slowed the repetitive control ~8%. Do not change the selected MA1907
patch. The [arithmetic oracle](../LR614/ARITHMETIC.md) and native
generator remain available for future architecture-specific work.
