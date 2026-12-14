# MA3294: A valid old stamp is not evidence of unchanged inputs

Several clean-patch runners decide to reuse a stamp by comparing
the saved engine hash against the stamped output. That check
alone cannot distinguish a fresh generator edit when the old
output is still present. This helper binds the precursor bytes,
command, caller-supplied tool inputs and phase receipt before
reusing a producer stamp. It still verifies the resulting exact
Git blob and the successful log digest.

The native shell smoke test proves that identical inputs reuse
the result; a changed precursor, invocation argument, receipt,
log or stamped output regenerates it. The helper is available for
future clean seal stages. It does not rewrite already-qualified
artifacts or change any production code.
