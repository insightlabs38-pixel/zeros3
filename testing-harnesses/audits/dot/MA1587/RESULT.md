# MA1587: paired cursor holdouts with multi-megabyte real journals

Repeat MA1586 against the same right-sized-scratch baseline using
two independent long-key histories. One has 6,200 distinct PUTs;
the other has 6,900 PUTs across 383 keys, a checkpoint, and an
append. Default 16 MiB proof blocks. Five interleaved pairs; 80
exact cursor results. All earlier frame and digest checks remain.

| History | Prior/current offset | Paired CPU ratios | Median allocation ratio |
|---|---:|---|---:|
| Distinct keys | 5,859,084 / 5,885,544 | .755 / .696 / .921 / .271 / .272 | .945 |
| Overwrite and checkpoint | 7,125,172 / 7,154,208 | .885 / .766 / .769 / .781 / .779 | .907 |

Wall medians .684/.769. Every CPU pair improved, but the two
.27 ratios on the distinct-key history include slow baselines;
the remaining three still improve 8–30%. The fresh 52 KiB
lane in MA1586 did not warrant extra code on its own. Proceed
with a guarded standalone patch only for same-block unsealed
cursors that would otherwise rehash at least 1 MiB and cannot
already reuse the entire current block. No format change.
