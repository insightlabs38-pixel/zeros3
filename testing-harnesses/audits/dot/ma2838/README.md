# MA2838: metadata windows helped locality, not raw40 CPU

Both physical layouts returned the same proof for 786,432 sampled
payload ranges across counterbalanced warm local reads. The trial
kept complete payload SHA checks in the timed path. Preflight checked
every compact metadata row and its full digest.

- On clustered ordinals, a stock eight-slot 4 KiB window reduced
  metadata file calls 85–87% and CPU 22–29% versus direct stock.
  On uniform ordinals the same stock window used 18–22% more CPU.
- Raw40 used 13–20% fewer metadata calls than stock with windows on
  clustered probes, but still used 7–14% more CPU; all 12 clustered
  pairs were slower on this measure.
- Uniform direct raw40 still cost ~15–16% extra CPU in the paired
  medians. The one faster uniform window cell did not reproduce on
  the other pack. There is no blanket index-layout or window-policy win.

These are local record-file probes, not the normal ZeroS3 locator
read or remote transport. Keep the [physical block savings](../ma2837/README.md)
as evidence, not a format recommendation. The next appropriate test
is native index loading and locator formation, not another mock GET.
[Paired evidence](raw/summary.json).
