First full normal attempt: existing compression, ordinary small-merge,
all 13 crash cuts and four replacement-proof controls passed. The new
holdout's first arm was not a CLI-equivalent test: df72TestOpts inherits
the digest layout (enum zero), whereas serve defaults to locality.
Digest fallback wrote 4,477 reported bytes and changed neither physical
inventory nor signed format. No result from that arm supports widening
the guard. Keep digest as a negative control and explicitly select the
CLI locality mode for the main arm. The candidate production patch
and its existing guard are unchanged.
