# MA3047 · Hold global cutoff and final reservation

All 189 strict cutoff controls and 72 envelopes, references and
copy layouts matched exactly. Wide mostly incompressible release
inputs sometimes ran faster with the cutoff, but a 128 KiB matched
control spent 16% more CPU (5% A/A spread). The cutoff fails its
no-regression gate. Keep stock; don't infer an optimizer speedup.

Final reservation did not reduce allocated bytes in the wide raw
fixture and only about 0.7% in the smaller matched fixtures.
Source review found that with program=0 the all-literal fixture
cut a single 4 MiB ADD, even at a smaller span. Test a verified
multi-frame fixture before ruling out a more focused reservation.
