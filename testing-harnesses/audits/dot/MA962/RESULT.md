# MA962: qualified STORED-only ZIP worker gate

Pristine closed DF64. Scan the requested segment roster before launching parallel ZIP jobs. If every overlapping segment is raw or STORED, replay in order without workers. No changes to DEFLATE batches, read-ahead, checks, format or body source. This is a standalone optional patch; it does not include MA949 or cache accounting.

Two independent archives made from curl and nginx release bytes passed 14 signed comparisons (whole and native ranges), including a DEFLATE peer, raw directory and single STORED entry. Scoped race, DF64 descriptor, producer identity, exact zero-fuzz replay and standalone Linux amd64/arm64 builds all passed. Patch SHA-256: df773cf332ed0b9400117877f39ab16f052799fc31101a9e131518c3adc6370f.

Performance evidence is MA957, not this qualifier. Warm whole STORED fanout reduced allocations by roughly 55–57% and allocated bytes by 16%; tiny/DEFLATE ratios do not warrant a speed claim. No full-suite run or production integration.
