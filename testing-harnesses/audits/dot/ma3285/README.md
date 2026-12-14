# MA3285: Counted detached arenas remove dense allocation growth

Count nonempty sessions and live part slots while holding the
same snapshot lock, then allocate both detached arenas exactly
once. No additional journal state or persistent density hint.
The two-pass candidate keeps the same copied identity, immutable
part references and observed order as MA3278.

| 65,536 added sessions | Compact baseline / one-pass arena / counted arena / one-pass duplicate |
| --- | ---: |
| Empty | 15.29 MB / 69 KB / 70 KB / 70 KB |
| One in seven populated | 17.38 MB / 4.28 MB / 1.51 MB / 4.28 MB |
| Fully populated | 29.97 MB / 31.97 MB / 10.05 MB / 31.97 MB |

Dense medians fell from 54 and 59 ms in the matched one-pass
arms to 40 ms in the counted arm. On mostly-empty 65k input,
the extra map pass was slower (18 ms vs 12 and 14 ms), and
all-empty was also slower than one-pass. The allocation win
does not establish writer latency while Store.mu is held.

Normal and race both passed exact observed multipart and full root order,
diagnostic identity, first-part visibility and physical lifecycle
controls. No publication format or runtime default changes.
[MA3287](../ma3287/PLAN.md) measures mutex time and actual signed
writer tails separately before any choice about this route.
