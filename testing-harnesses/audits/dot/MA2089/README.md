# MA2089: exact-width compact program offsets

Standalone against `4074ce8cc838b1dfee37962979978d1adcefa1ea`, engine
`47c4742d5c84dac164a407d2645991cb2fe767da`. Cache program offsets use
one 32-bit word when all fit, and low/high pairs otherwise (including
absolute offsets beyond 4 GiB and the signed fallback). Infer width
from the vector length; cache byte accounting uses actual width, with
no new header field or encoding format. Identity and read bytes stay
the same. Reviewed producer digests did not change.

The patch also updates the type of existing zero-offset DF42 fixture
slices, without changing their expected values. Fresh portable staging
checks both files. The [MA2087](../MA2087) actual release frame panel
charged 8.2–11.5% fewer program bytes. This is memory saved in the
compiled program form, not whole-process heap or latency.

Qualification: 144 exact release envelopes/layouts, 54 native signed
lifecycle responses, native shared and windowed readers, nine focused
and four race tests (including the windowed read). Both canonical
Linux builds and fresh portable patch staging passed.
