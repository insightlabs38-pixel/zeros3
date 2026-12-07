# MA320: Compare probability snapshots instead of writing dirty bits per token

**Selected for repetitive native blocks.** The encoder compares the
exact source probabilities at each existing price refresh and only rebuilds
changed groups. No added write to the token emission loop, no extra price
lag, and no stored format or output change. The per-encoder memo costs
2,064 bytes and persists only with its existing native working state.

| Full native payload construction | CPU candidate / stock | A/A |
|---|---:|---:|
| Generated structured logs, 64 KiB blocks | .977 | 1.018 |
| Periodic rows, 16 KiB | .880 | 1.014 |
| Periodic rows, 64 KiB | .797 | 1.015 |
| Repeated config, 16 KiB | .883 | 1.007 |
| Repeated config, 64 KiB | .848 | 1.000 |
| Runtime source, 64 KiB | .964 | .933 |
| Tool binary, 64 KiB | 1.024 | .999 |

Five paired rotations across twelve full payload lanes, including block
framing and block SHA, all exact. Ordinary source and binary are mostly
neutral; this is not a general pack, planner, or signed I/O speed claim.
The prior dirty-bit arm slowed mixed sources; this arm avoids that write.
On the periodic unit fixture distance/normal visits dropped from 29 to 2.

At every witness epoch, the optimized prices matched complete refresh.
14 additional encode lanes, 30 alternating primed/different model and
aborted-output cases, native DF23/DF29, and targeted races passed. The
clean disjoint sync rebase also passes native, vet and standalone build.
