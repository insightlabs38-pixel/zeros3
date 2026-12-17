# MA4904: reuse already-canonical native digest strings after validation

Native descriptor decoding validates every digest, then re-encodes even
the overwhelmingly common already-lowercase result. Try two local
ways to recognize canonical case after the very same validation.
Mixed-case accepted input still gets normalized. The other use
of normalizedSyncDigest (such as path/header-derived strings) is
untouched: keeping the original string there can retain a parent
buffer. The native descriptor's strings are independently JSON-decoded.

Verify normalized bytes, all original error ordering and wording, and
real signed two-peer planner outcomes. Report both allocation and live
heap after GC, because reusing input string backing can be a tradeoff,
as well as CPU. No validation or protocol change; experiment only.
