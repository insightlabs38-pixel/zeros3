# MA3193 · Density reduced encoding work, but not robustly CPU or writes

Ten scopes per arm replayed real curl, CMake and libarchive histories
against the actual optimizer, not the fixed request stream. Three
policies at four equal physical budgets produced 120 exact optimizer
graphs and checked out each live object exactly. Reuse did not hide
new dependent misses. Each pass preserved the current used-entry
protection and block ceiling.

| Physical cap | Stock encodes | Density, strict rank | Density including equal rank |
|---|---:|---:|---:|
| 32 KiB | 699 | 687 | 681 |
| 64 KiB | 699 | 675 | 669 |
| 128 KiB | 696 | 645 | 633 |
| 256 KiB | 675 | 618 | 582 |

The strict-rank variant wrote fewer file bytes at all four caps, but
both variants took about 1.5× stock CPU at 128 KiB in these single
runs. The equal-rank variant wrote ~2.6% more at 256 KiB; the strict
one wrote ~7.8% less. Results are tiny sub-MiB stressed budgets,
not a measured default-case win. At the fitting 1 MiB control
[LR872](../lr872/README.md) had no modeled replacement work at all.
Hold the default and retain the native replay and candidate code.
