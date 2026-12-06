# Reproduction

Start with MA215 cumulative source (see the DF45 ledger) and Go 1.27.0.
Apply the stage's code/lab.patch without fuzz to a scratch package and
copy signed_fields_test.go.txt to a Go test. code/run.sh runs the
original independent same-body and unique-body ext4 fixtures. Run the
timestamp test independently against the timestamp lab; raw proof
receipts include the actual commands. For grouped/cycled inputs, apply
patches/slot-preview.patch after code/lab.patch and use
code/strata_test.go.txt *instead* of the original test. For each of
mixed=run,cycle, set MA216_UNIQUE and run the build test on a fresh scratch
root before the signed test at 128 and 1000. Inspect the per-cell
environment variables in the test. Round order rotates to limit drift.
All profiling switches are serial lab-only; do not deploy them.

Apply patches/selected.patch instead, to clean MA215, for the
non-instrumented one-slot candidate. Equivalent: run code/exact_quote.py
with input and output path then gofmt. Test against the pinned DF45
native suite, no experimental switches or timestamps.
