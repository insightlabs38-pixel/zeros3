# MA1174: qualify clean per-compressor COVER scratch

Strip test instrumentation, lazily allocate one bounded scratch for
ordinary small-record contexts, and leave native larger dictionaries on
the original path. Verify byte-exact train-against-pristine COVER outputs
with growing and shrinking real batches, max scratch, exact signed
pack replay, original preset/repack and producer identity tests in ordinary
and race lanes. Freeze the patch against exact DF69/70 with zero fuzz.
Keep independent of compressed probe carry and alternative context sizes.
