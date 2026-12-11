# LR439: random offsets alone do not solve the pack threshold problem

**Decision: hold all sampling policies tested here as defaults.** Exact
native replay covered 341 live raw records across six packs: official curl
8.14.1 and nginx 1.28.0 gzip data mixed with extracted source text in three
orders. The per-record native compressor payload oracle gives 27.49–28.03%
on curl and 28.26–29.92% on nginx. That is not a filesystem allocation
measurement; LR438 has the actual forced-rewrite allocation control.

At a 35% threshold all should skip on this receipt. The prefix model falsely
chose two packs, fixed centers chose none, and uniform byte-offset draws
with replacement wrongly chose 489 of 1,536 attempts (six packs, 256
deterministic seeds). An empirical ambiguity band chose 50 wrongly and
abstained on 1,093; exact unseen-byte bounds abstained all 1,536 times. At
28%, the guarded model got 142 decisions right, 111 wrong, and abstained 1,283.
The prefix got four of six right and centers three of six. Random sampling
spent approximately 0.52–0.63 MB per pack versus 1.35–1.51 MB for centers:
a conservative fixed draw count assumes the largest eligible record each
time, and duplicate draws reuse its outcome. Thus this is not a matched
realized-budget comparison or evidence that randomization inherently loses.

[FAST '13](https://www.usenix.org/system/files/conference/fast13/fast13-final38.pdf)
motivated uniform locations rather than records. [FAST '16](https://www.usenix.org/system/files/conference/fast16/fast16-papers-harnik.pdf)
motivated an explicit unresolved state. The empirical ambiguity band is not
a confidence guarantee; the exact bounds are valid only for this additive
per-record oracle. [RubikFS, FAST '26](https://www.usenix.org/system/files/fast26-huang.pdf)
addresses mixed-data compression by changing read-only placement, not by
estimating a rewrite at an unchanged layout. The transferable conclusion
here is to measure positional variance and actual bytes probed, not change
the pack format. Initial fixture reached no sealed packs because objects
were too small; its failed receipt is retained, and the completed fixture
joins the same bytes before ordinary native storage.
