# LR134: plan-cache timestamp and admission policies (negative with evidence)

Five full primary papers, including OSDI 2026 S4-FIFO and Merlin and
October 2026 size-aware caching. The ideas were mapped to DF45 ranked
LRU with same-pass protection, persistent timestamp costs and
filesystem-rounded entry sizes. See [SOURCES](SOURCES.md). Prototypes
do not change the default or claim to reproduce the authors' systems.

**Trace + model:** 64 native passes over four timelines yielded 1,890
cache lookups and 344 per-timeline distinct observed entry files.
Two generated histories and two whole-optimizer holdouts used real
Go standard library content plus deterministic edits. 480 fixed
shadows and 480 separately labeled size-stress shadows compared ranked
LRU, first touch, second chance and value per allocated byte.
First touch saved **zero timestamps in every cell**. Value made one
generated broad/tight weighted cell 56.35→64.30%, but the real wide
holdout could regress slightly; synthetic size stress widened both
positive and negative tails. Weighted hits are modeled, not CPU saved.

**Native whole optimizer:** Separate held-out budgets and real
persistent files, three policy orders and all exact plan signatures.
In the 11-file holdout (42 passes/policy per budget), 512 KiB gave all
three **255 P hits**, **183 D hits**, **900 timestamp calls**, and
**1,492,440 bytes written**. At 128 KiB value gained no P/D hits,
issued **231 vs 222** stamps and wrote **705,891 vs 692,886 B**.
The 32 KiB and smaller independent holdout showed no consistent
difference. Timer shifts did not establish causal improvements when
native operations were the same. Every per-epoch plan digest matched.

**Decision:** do not change recency or victim rules. Better modeled
victims did not preserve useful work on native held-out data. Revisit
only with longer traces showing repeated per-pass touches or sustained
competing priorities under real budget pressure.

**Timing confirmation:** pin-to-one-core recheck at 512 KiB across all six
orders, 84 passes/label: stock 15.56 ms, stock alias 16.08 ms, first touch
15.29 ms. Each made exactly 1,800 timestamp calls. The apparent larger
speedup in the first panel falls within the measured stock/control spread
in this recheck.
