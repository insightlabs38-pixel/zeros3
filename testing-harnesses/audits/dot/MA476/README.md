# MA476: wide recipe cache admission under churn

**Completed model; no production patch selected.** Use MA471's measured warm physical-range costs and its separately measured first-miss surcharge. Charge entries 126,556/863,372 B resident. Simulate the existing cache's FIFO eviction order, not LRU, at 1/4/24/96 MiB effective derived space. Compare eager admission with a bounded 256-slot, exact-object second-observation filter. Seven fixed synthetic reuse traces, 8,192 reads each, pure 128, pure 1,024 and mixed widths: 168 cells. Neither wall time nor allocator activity was measured here; the inputs are measured and the replay is modeled.

Example: pure 1,024 columns and 24 MiB. Share of modeled allocated bytes saved versus no derived cache (negative means a regression):

| Read pattern | Eager | Second observation |
|---|---:|---:|
| Single-pass scan | −9.1% | 0% |
| Random large working set | −8.5% | −0.1% |
| Read exactly twice, then expire | 29.9% | −4.6% |
| Read four times, then expire | 49.4% | 32.2% |
| Zipf reuse | 24.8% | 30.9% |
| Hot set mixed into a one-pass scan | −4.3% | 13.7% |
| Strided second sweeps over oversized batches | −9.1% | −4.6% |

The second-hit filter helps polluted caches but pays a missed opportunity at two touches; it is not a universal policy. For a shared cache, the next useful choice is pressure-sensitive probation (prove alternating bursts and scans in an actual native store), not an unconditional eager or second-hit default. Keep the default unchanged until direct bounded experiments discriminate. Run `python cache_admission.py >model.jsonl`. This model ignores other cache keys/entries, real interleaving, device behavior and cold component reads; effective derived budgets bracket residency, not total RSS.
