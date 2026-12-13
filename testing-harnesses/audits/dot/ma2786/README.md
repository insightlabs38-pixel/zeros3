# MA2786: optional direct primary for packed request windows

Use the existing hottest-first primary selector in the window path
instead of collecting every physical copy when only the first can
be used. No change to ordinary CAS, opt-in status, codec checks,
retirement, fallback, pack format, or producer closures.

The exact owner, identical owner placebo, and independent candidate
matched 4,608 signed responses in default and opt-in window lanes.
No lane crossed the predeclared >8% plus six-loss regression gate.
Window arm paired CPU/wall ratios 0.917/0.930 versus placebo
0.974/0.972; candidate was faster in five of eight, not a
repeatable broad serving claim. Default timings showed large placebo
variation. Selection work reduction was demonstrated by MA2784,
not inferred from counters in these timing runs.

Separate native trace confirmed 160 focused and 191 race-mode physical window fetches per
96 exact signed window requests. Concurrent misses can vary those counts.
Tier precedence/lifecycle and producer identity controls passed.
The standalone patch reproduces the sealed source with zero fuzz.
