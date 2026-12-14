# MA3180 · Real request-local piece reuse for background materialization

MA3176 found all 479 checked packed reads were raw, with only 214
distinct records. Reusing compressed input would not address this lane.
Test 12 and 16 MiB request-local piece caps against 8 MiB stock and
unchanged stock control. Limit eligibility to whole background authority
materialization, preserve the no-fill serving-cache policy, and leave
regular reads, proof and remote admission unchanged.

Use the same byte-proved, real curl release delta from MA3176. Probe real
successful record count and bytes, actual request-local retained byte
high water, whole cumulative Go allocation, and output on all arms.
Do not infer live process memory or a global policy from the older
trace-only LRU model. The requested cap must not be exceeded. Require
consistency across five interleaved rounds before spending two-reader or
separate archive validation time. No proposed default without those
follow-ups.
