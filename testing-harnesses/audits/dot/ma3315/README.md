# MA3315: DF100 post-prune memo scratch

At 360,000 selected rows, three ordinary repeats (median;
memory is bytes allocated by the isolated post-prune step):

| Memo state | Stock ms / bytes | Direct + exact miss check ms / bytes |
|---|---:|---:|
| absent | 4.25 / 11,526,144 | <0.001 / 0 |
| populated, no matching roots | 15.24 / 17,822,912 | 9.01 / 0 |
| populated, some matching roots | 15.71 / 17,822,912 | 25.83 / 6,296,768 |

Also run at 18,000 selected rows with 65,000 memo inputs.
Membership and charged bytes agree with the incumbent in all
arms. A controlled atomic replacement at the no-hit boundary
must retry; the replacement remains immutable and the selected
root is removed. Native DF100 large, below-floor, disabled,
concurrent-writer and damaged-checkpoint cases passed ordinary
and race. The experiment does not change persistent frames.

Hold the non-nil paths: overlap regressed CPU, and the disjoint
case alone does not establish a policy. [MA3321](../ma3321/PLAN.md)
isolates only the absence shortcut, retaining incumbent behavior
when a memo is present. This is not whole-prune latency.

[Normal samples](raw/focus.log) · [Race](raw/race.log)
