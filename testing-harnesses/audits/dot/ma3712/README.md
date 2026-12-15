# MA3712: five reconstruction changes composed and qualified

This is one forward patch for the exact DF106/107 close, not a stack
of differently stamped diffs. It combines verified raw-delta literal
cursor, LZRC prefetch roster, bounded whole ZIP scratch, large STORED
entry buffers, and exact-tail STORED read-ahead. No format or serializer
change. Apply to the pinned owner; the inverse preserves exact stock bytes.

Nine native ordinary and eight runtime-race groups passed with exact
independent producer attestation and Linux amd64/arm64 builds. Both test
lanes matched 21 raw-delta signed responses, the LZRC whole/range fixture,
ten indexed ZIP signed responses, large/small STORED whole and range
checks, and the short-segment no-output error. No fallback was accepted
for signed authority controls. Existing integrity and declared-size
coverage passed. MA3714 separately prices the actual composed engine;
standalone speedups should not be added.
