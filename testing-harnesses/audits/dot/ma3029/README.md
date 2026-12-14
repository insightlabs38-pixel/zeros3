# MA3029 · Standalone exact single-digest diff shortcut

[sealed-df9293-single-digest-diff.patch](sealed-df9293-single-digest-diff.patch)
applies to pinned DF92/93 close `619728c8156c3cf814211c0eee9e356c83e35194`.
It supersedes MA3017 rather than stacking its producer stamp.
Three positions only reject the optimization; the ordinary
ordered comparison proves every row and body length. If the
specialized prefix stops early, the generic walk resumes at
that exact offset. Identity, signed network and response
semantics are unchanged.

MA3026's equal one-digest kernel used 90% less paired CPU and
nearly all map allocation disappeared. Not a real network
wall-time claim. The clean build matched 18 signed comparisons
per phase on native repeated-block objects, plus a matching
sample foil with a different unsampled digest. All 23
focused/race groups, Linux amd64/arm64, exact reapply and proof
closure passed. No fresh full root-suite run.
