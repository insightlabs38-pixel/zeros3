# LR145 reproduction

Build code/cuts.go with Go 1.27.0 and run it in an empty scratch
directory. No input/network needed. The model mirrors fixed ordered
next-fit with a shared tail rule and 44-byte headers. Its one-batch
short tail is treated as a forced maintenance carry; generic compact
may defer it. Print ordinary, rounded, data-only and maximum fractional
timestamp charging for each controlled shape/target/epoch. Actual
sizes never substitute for a compressed or allocated byte count.

Start the actual encoder/planner harness at MA221 selected source
b957ba9bf65d68e665d04f2eb31f1b56aa8e16756cad7011f366475023adb003. (Git report and selected source
SHA are separate; see DF45 ledger for source SHA). Copy
code/native_cuts_test.go.txt into a root test package and run
TestLR145NativeManifestWidthCuts. JSON and binary serializers and
the actual source planPackBatches remain unmodified. It deliberately
manufactures a fixed near-threshold target from epoch zero; these
epochs should not be counted as independent normal traffic results.

The initial model pilot failed to reset the derived knife-edge target
between seeds; report figures use the corrected model. Pilot is
excluded from claimed cells. No cold pack recode, copy, transport
or durability experiment was attempted.
