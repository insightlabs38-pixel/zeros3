# MA3016 · Hold adaptive map reservation on an equal-list phase shift

Against the fused MA3014 path, repeated rows used 27.97 MB→
0.44 MB cumulative allocation across 32 comparisons per
capture, and CPU was 0.323× in all eight pairs. Equal unique
CPU was 0.962× versus A/A 1.025×, with ~1.6% more allocation.

When the same ordered list began with repeated rows and then
shifted to unique, adaptive allocation rose 10.9% and CPU
rose 23.2% (A/A 1.018×; only one faster pair). Its late
promotion had to copy a table that had already grown.
The gate rejected adaptive reservation. Keep MA3014 fused
math and default reservation. All 168 arithmetic captures,
18 signed archive pairs and independent DF93 oracles matched.
