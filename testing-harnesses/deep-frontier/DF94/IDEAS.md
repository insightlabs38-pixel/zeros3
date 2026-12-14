# DF94 open research (only what remains genuinely open)

1. **Trial encoding is now the largest single cost of a cold in-memory pass** (xdEncodeFramed 23% of dev CPU after C2,
   ~80% of it inside compress/flate). An exact memo of identical programs across localities saves nothing
   (raw/trial-dup.txt: every duplicate is an empty program). What remains is a cheaper *ranking* of trials before the
   full encode (a predicted size from the program's literal bytes and copy count, encoding only the trials that can
   still win). That changes which options the solver sees, so it needs the same end-to-end store/objective A/B as
   DF94's stride, on dev and held-out families.
2. **Compact anchor table** (code/zeros3_df94mlab_test.go.txt `TestDF94CompactLab`, 32-bit entries: tag8 | pos24 for
   bases up to 16 MiB). On the dev captures (raw/compact-lab-dev.txt): build −7% / −21%, match −10% / −16%, envelope
   bytes +0.0007% / +0.011% at load 0.5 / 0.67; table memory −50% / −68%. Not adopted: build plus match are ~38% of the pass, so the expected
   pass gain is ~4%, inside the 1–7% run-to-run CPU variation of a single arm (raw/ab1-stride-diag.tsv), and it
   needs two table widths in the matcher, the windowed matcher and the table pool. Worth revisiting together with a
   memory-bound workload (many concurrent indexes under GOMEMLIMIT), where halving index memory is the real gain.
3. **Union indexes** (verifyShortlist, 0.87 CPU-s of 16.6 on dev) are 76 builds over 71 distinct base sets, so a
   cache would save ~5 builds. Composing a union from per-base indexes would avoid them, but changes Slots/drop order
   (and so matches) unless the per-base tables are merged in base order; an exact merge was not attempted.
