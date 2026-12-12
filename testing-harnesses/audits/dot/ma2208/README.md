# MA2208: Preserve within-stub policy and limit cross-stub transfer gaps

Paired cold signed replay on the three-origin actual bundle from MA2207. Compared stock, existing full cross-stub gap, and aligned cross-stub gaps of no extra page, one extra page, or four extra pages. Within-stub merging is unchanged for the limited variants. Five interleaved repetitions, 150 exact responses. The alternate origin proxy adds a fixed 8 ms per GET; it does not model a throttled or live-cloud service.

| Shape | Stock GETs / bytes | One-page GETs / bytes | One-page wall at 0 ms / 8 ms |
|---|---:|---:|---:|
| Whole | 7 / 2,183,592 | 6 / 2,199,976 | 1.119× / 0.615× |
| Wide | 6 / 1,458,176 | 5 / 1,474,560 | 1.057× / 0.974× |
| 4 KiB | 1 / 32,768 | 1 / 32,768 | 0.991× / 1.007× |

The one-page bridge costs one 16 KiB page per affected request and removes one GET in every measured whole/wide repetition. Whole with delayed origin improved in 5/5 comparisons; at zero added delay high-level timing was not reliably better. Zero bridge matched stock GETs and bytes. Four-page and full-gap variants cost more additional transfer, and four pages was 1.203× in the zero-delay wide lane. Keep this experimental pending corpus and link holdouts; no general default switch.
