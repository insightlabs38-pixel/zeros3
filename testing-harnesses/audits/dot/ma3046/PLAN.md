# MA3046 · Port the preferred audit to the exact DF94-close source

DF94 closed while MA3040 was qualifying. Preserve the prior DF92/93
standalones; prefer one port to the current closed owner rather than
spending another broad run on MA3043 against the old owner.
Use MA3043's exact region proofs to compose MA3040 into MA3039 after
both standalones qualify. Strip generated sections from the semantic
patch, require a zero-fuzz apply and exact inverse on DF94, then
regenerate the line map and source digest with the DF94 producer
closures unchanged. Add DF94 matcher/index tests and the two corrupt
delta-base controls to the preferred suite. Keep the independent
MA3045 test-only correction out of the production patch.
