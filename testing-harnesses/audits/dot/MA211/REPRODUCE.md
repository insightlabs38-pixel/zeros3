# Reproduce MA211
Restore selected MA210 from ../RECENT_DF45.md and apply the selected
patch with zero fuzz. Build the base / 64 KiB / 256 KiB / lazy /
combined binaries from patches or code/variants.py. Use Go 1.27,
root store_test.go and the generator, checkpoint and history test
sources renamed *_test.go. Use a disposable ext4 directory. Run
code/run.sh with a mask appropriate for your fixture host. It seeds
actual J1 stores, clones one per trial, rotates all binaries for
each case and checks the file SHA plus exact native opens.
Run code/summarize.py against the logs to assert matching fixture
digests. For writer counts prepare the instrumented tree documented
in code/meter.py; native decision samples use uninstrumented binaries.
Raw tarball contains exact measured samples, race outcomes and pilot.
