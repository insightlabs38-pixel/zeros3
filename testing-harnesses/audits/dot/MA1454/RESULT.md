# MA1454: cheaper preset suffix policies on 272 verified packs

An independent nginx release joins curl, libpng, Pingora and zlib. Seventeen source/count settings, four rotating repeats, four arms: stock, one suffix selected by eligible row count, one selected by total eligible raw bytes, or a small-suffix rescue only after stock rejects. All records passed full pack verification and each arm reproduced its own pack identity.

| Policy | Settings with fewer / more filesystem bytes | Median stage-time ratio across settings |
|---|---:|---:|
| Row count | 6 / 1 | 0.94× |
| Raw-byte bands | 3 / 0 | 0.94× |
| Rescue after stock refuses | 5 / 0 | 1.15× |

Row count alone cost 4 KiB on the 256-record curl pack despite savings elsewhere. The preselected byte bands were cheaper but missed several gains that rescue or four-way pricing captured. Rescue avoids replacing all accepted stock dictionaries and saved 4–16 KiB in its five wins, but still has unproven safety on new mixtures and adds cost even when it ultimately refuses. None changes the default yet; the next useful gate is exact net byte payoff without an extra full pricing pass.
