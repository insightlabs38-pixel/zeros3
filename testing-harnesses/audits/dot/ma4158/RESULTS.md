# MA4158: same-object CLR method pooling still loses with token normalization

Four official pinned NuGet assemblies (Roslyn, CodeAnalysis.Common,
System.Text.Json, Newtonsoft.Json), 16 exact arm rows and 4 exact rebuilds
agree normal/race. Each method body is reconstructed byte for byte, without
loading/executing it. Compare 64KiB grouped frames and one whole method
lane. Split operand locations/values are priced and carried, not ignored.

Factoring IL token operands alone increased compressed bytes in all eight
simple-split conditions; adding local signatures and typed catch operands
did not reverse any. Whole Roslyn grows from 997,212 B raw to 1,190,080 B
split or 1,200,493 B pooled. The strongest **incremental** pooling arm is
extended holes on whole CodeAnalysis.Common: 448,890 vs 449,064 B (174 B
smaller), but still 74,467 B larger than raw. Pooling worsens split-alone
in the other 15 conditions, despite many matching normalized bodies.

Reject same-object pooling for now. This is a method-lane price; do not
infer identical behavior for complete binary storage or nearby builds.
A useful next screen is external reuse against an already-retained
previous assembly, charging explicit old-body/range descriptors and old
dependency retention after expiry.
