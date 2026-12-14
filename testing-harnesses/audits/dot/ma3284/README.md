# MA3284: Deferred promotion lowers unforced origin bytes on bursty signed reads

Stock grouped hedging and the deferred span-door trial ran through
signed ZeroS3 front and a signed loopback origin over genuinely
offloaded packs. No speculative request was manually held. There
were 768 exact signed responses in the normal plus race lanes,
across four shapes, two origin delays and A/B/A controls. Counters
distinguish declared range length from actual origin body writes.

| Whole replay (actual origin body bytes) | Existing grouped / trial / existing grouped |
| --- | ---: |
| Same-span cohort, 8 ms, normal and race | 96 / 16 / 96 KiB |
| Distinct same-chunk spans, 8 ms, normal and race | 96 / 32 / 96 KiB |
| Spread across chunks, 8 ms, normal | 592 / 128 / 592 KiB |
| Spread across chunks, 8 ms, race | 950.2 / 128 / 592 KiB |
| Serial rereads, all control cells | 96 / 96 / 96 KiB |

Without injected delay, the ordinary same-span and two-span cohorts
used the same 96 KiB in both policies, and spread still read less.
The trial issued **zero** hedges in these normal and race cells;
the main result is less early promotion/amplification, not better
hedge timing. The held-owner study already established that a
later promoted read can move the bytes back into the total.

Client elapsed time is not a uniform improvement. A normal delayed
serial cell had a 48 ms trial maximum versus ~10 ms twice for stock,
while its race cell did not show the same loss. The race delayed
two-span median grew ~23.5→26.3 ms despite lower bytes. Keep this
as a trial until the [counterbalanced repeat](../ma3286/PLAN.md)
separates a persistent cost from host timing noise.
