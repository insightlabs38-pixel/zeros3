# MA4198: bounded raw sampler, clean native patch

One pristine DF110/111 producer stamp. Select the bounded sampler only
for raw sealed packs with at least 16,384 records, all live. The default
raw pack, selective compression and quiet segment controls remained exact.

At 512, 16,383, 16,384 and 65,536 records, all-live and half-live
fixtures matched stock float bits, selected bytes and reads under three
sample budgets. Nine exact group receipts normal and race. Both Linux
builds passed; the reverse patch reproduces the pristine owner exactly.
The 16,384 fixture qualifies the guard and correctness, not its optimal
performance cutoff.

[MA4184](../ma4184/RESULTS.md) measured 541.0→28.1 KiB allocation and
2.33→2.16 ms in six paired 65,536 all-live local trials. Partially live
was slower despite allocating less. This patch is saved for port/review;
there is no server-wide latency or full-repack speed claim.
