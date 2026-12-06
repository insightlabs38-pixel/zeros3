# Reproduce MA212
Restore selected MA211 (../RECENT_DF45.md). Apply the separate anchored
or fill preview; use base for stock. Compile exact Go 1.27 binaries with
code/adopt_test.go.txt and code/generator_test.go.txt plus store_test.go.
Native run.sh clones the LR137 4096/16384 fixture roots and rotates the
three variants; every publication verifies native opening and archive.
For stress, code/stress.py uses a runtime min-fill control in a lab-only
tree; freeze the corresponding min parameter for each 24-generation
scratch clone. Adapt absolute CPU masks to your local environment.
Set LR139_EXPORT in native export runs for old and current flat bytes,
then run LR139 extents.py, followed by MA212 padding.py for the
counterfactual. The padding model isn't a production reader/writer.
Concatenate qualification.tar.gz.part-* in lexical order before extraction.
