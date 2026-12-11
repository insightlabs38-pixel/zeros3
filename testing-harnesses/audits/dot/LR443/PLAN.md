# LR443: attribute small-record training gains to corpus similarity

[Recent short-packet work](https://www.mdpi.com/2079-3197/14/12/320)
demonstrates the value of a small shared prior on short independent
payloads, but also reports important flow/capture overlap and weaker
cross-corpus sampling. That is a different arithmetic coder and packet
domain; do not import its ratio or timing. The existing ZeroS3 preset
codec and LR442 release holdouts can test the transferable question:
does the kind of training data matter independently of the dictionary
cap? LR305 already held a metadata-only format change on whole releases.
This follow-up stays in the existing same-format dense small-object lane.

Freeze the held prefix parity and number/sample rule. Only restrict the
training half to ordinary object bodies or manifest bodies, and compare
both to the mixed baseline at the same selected context cap. All policies
still require the existing entire-batch holdout and exact encoding
condition. Report separate manifest/object stored bytes, labor to choose
the context, actual packs written, and signed replay across a true
independent retained family rather than fitting by per-family result.
Continue only if LR442 shows at least one genuine in-scope benefit to
explain; otherwise record the no-transfer result and move to a new audit.

The [original COVER paper](https://doi.org/10.1145/2872427.2883042)
selects segments within epochs to capture locally repeated k-mers.
A metadata/body training split changes the input to that selection, not
the physical context contract, and can lose corpus coverage even when
within-kind matches improve. Keep the stock mixed arm to detect that.
