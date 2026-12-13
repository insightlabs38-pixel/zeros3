# MA2511: reuse the already size-checked namespace commit body

Against exact DF86/87 preview b51, isolate duplicate encoding from the custom
formatter. Reuse immutable bytes if backing capacity is at most 1 MiB, with
at most two concurrently alive windows. Large windows keep the prior path.
Signature, control cap, reply count/version checks, commit preconditions,
and fallback stay in place. A/A/B forces the encode-on-send branch twice on
the same binary and compares it to keeping the already prepared encoding.
Time and total allocated bytes cover runNativeReplWindow, not describe and
plan. Real peers, signed commit, one common chunk and per-key metadata.
The observer adds one identical request copy in all arms; no cold-disk claim.

Result: all 18 signed windows produced the exact prior wire, counters and
restored objects; four focused and two race test groups passed. At 384 keys,
median run time was 19.1/19.7 ms for A/A and 16.8 ms for reuse, with
11.02/11.03 MB versus 10.67 MB allocated. A successful window retained
303,104 bytes between planning and sending. At 48 keys timing was within
A/A variation. Useful for metadata-heavy batches; no generalized peak
memory reduction claim. Retain as an optional tested patch pending final
integration and a staggered two-window heap test.
