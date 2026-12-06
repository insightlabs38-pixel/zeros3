# MA170: notify successful followers after their own durable slice

**Verdict: preserve a qualified preview, not a default.** LR107 measured
up to ~18 ms of mixed follower p95 after native J2 durability and apply
under injected delay. This patch depends on the separate MA169 preview.
It changes notifications, not ordering, writes, record types or bytes.

Mode 1 releases only independent, successful multipart followers; mode 2
also releases independent successful root followers. The synchronous
dispatcher, serial/terminal operations, compound callers and error
outcomes use the original close point. If a later slice panics, the
dispatcher still poisons the writer and fails unresolved requests;
it never revises an already published successful result.

| Shaped lane | Whole-drain | Parts only | Both classes |
|---|---:|---:|---:|
| Closed-loop 50%-parts, P2 total | 92.3 ms | 44.9 ms | 53.4 ms |
| Closed-loop 50%-parts, P4 total | 81.4 ms | 42.8 ms | 90.6 ms |
| Closed-loop 75%-parts, P2/P4 total | 69.0/69.7 ms | 35.0/38.4 ms | 77.2/70.1 ms |
| Scheduled mixed pulses of 8, P2/P4 p95 | 50.2/39.7 ms | 46.8/38.0 ms | 32.2/24.5 ms |
| Scheduled mixed pulses of 24, P2/P4 p95 | 91.4/79.8 ms | 94.1/90.3 ms | 77.7/80.4 ms |

The parts-only closed-loop wins coincide with fewer native flushes, 85
to 45 on P2 and 78.5 to 41.5 on P4 (medians), so early returns change
future grouping; do not credit the throughput win to wakeups alone.
At fixed offered rate, both-class release was consistently better for
smaller shaped pulses, but saturated pulses and some ambient tails did
not improve reliably. Offered-load p95 includes dispatch lag, sampled
separately. Six rotated repetitions per cell. No physical device or
end-to-end network improvement is claimed.

The deterministic native queue test verifies early multipart visibility,
the compound/leader/terminal fences, and retained successful results
across a later injected panic and reopen. The signed multipart suite,
J2 replay/failure controls and DeleteObjects passed under race.
Choose no default without further workload-specific evidence.
