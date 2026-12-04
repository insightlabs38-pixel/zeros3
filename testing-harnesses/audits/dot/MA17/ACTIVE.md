# MA17 active checkpoint

Defensive source review identified a potential high-priority correctness gap in the shared online maintenance grace gate: its documented drain guarantee needs to include unfinished prior grace work. Candidate retains at most one prior grace receipt, keeps the request fast path unchanged, and shares one budget across both waits. This is not a demonstrated deployment failure. Evaluate the patched primitive and existing benign maintenance and repack suites. Do not infer data loss or amplification from this inspection. More audit paths and selected performance candidates to follow.

Candidate base: DF32 tested engine 923d85ad260e35c603cdb0a66255267dc7682605. Candidate patch and a non-service contract test are preserved here; final decisions and qualification are pending.
