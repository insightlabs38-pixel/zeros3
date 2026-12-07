# MA467: why a narrow-width fast branch was not free

Go 1.27.0 had inliner cost 74 for the exact extracted baseline repPQunpack, below its default budget of 80, and reported inlining the call. The broad eight-byte-load body cost 116; the per-value wide-only body cost 120. Both stopped the helper from inlining. This supports, but does not itself fully explain, MA467's median 38.45% narrow microbenchmark regression. MA473 kept the original leaf and moved dispatch to the run level; the narrow median regression fell to 3.66%, but end-to-end evidence remained mixed. Neither candidate is selected.

Copy each raw/inlining/{base,word,wide-only}.txt to its own .go file and build it on its own with Go 1.27.0, using `go build -gcflags=-m=2 -o /tmp/ma467-inliner <file.go>`. Check raw/inlining.log for the exact diagnostics, including the baseline inlined call. These are deliberately isolated compile probes, not a benchmark.
