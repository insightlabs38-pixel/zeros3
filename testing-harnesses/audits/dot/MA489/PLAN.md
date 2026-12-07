# MA489: same-binary placebo for narrow read CPU drift

**Active.** The unchanged 16-column allocation lane has shifted in several A/B comparisons, including rejected variants. Compile one exact MA479 baseline test binary using MA483's fixed-work physical harness. Run that identical binary under A/B/B/A labels in four rounds and report the variation in 16/128/1,024 process CPU. No source, flags, data, cache or workload change between labels. This cannot prove a candidate good; it tests whether some apparent small-geometry differences can arise even with no intervention.
