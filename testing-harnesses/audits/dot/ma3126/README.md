# MA3126 · Typed describe dispatch on DF95/96-close

Qualified the narrow MA3117 dispatch reduction on the exact owner
e2a62797afa73f77d7e1a758e43c86e015f99e00. Native batch items use
already parsed fields; legacy v1 parses the existing flags once.
The staged patch changes neither the wire format nor the archive lookup.
It is separate from MA3122; stamped patches are not composable as-is.

Normal and race each passed 13 focused groups, including 2 signed
native envelopes and 12 signed v1 descriptors matched byte-for-byte
against an exact compiled owner-handler oracle, the authority
transfer/interruption control, and the signed bounded control.
Both Linux builds, producer identity, and zero-fuzz reapplication
passed. Candidate engine: 8046321941dde942b1185379b39d06590f763d9a.

MA3117's 24–25% allocation result was measured on DF94. This
qualification does not extend that figure to DF95/96 or imply an
end-to-end throughput gain.
