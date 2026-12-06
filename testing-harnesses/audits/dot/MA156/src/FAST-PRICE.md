# Candidate exact costing subproblem

The real writer calls native first; independent DEFLATE wins only
when it fits the original 1/16 savings rule and strictly beats the
native payload. The output length therefore equals the smaller of:
(1) independent length from a normal unprimed encodeIndependent
call; (2) encodeNative's length if successful. Raw length is the
independent fallback. Calculating (1) once per sample and using it in
each independent candidate score avoids repeating DEFLATE; final pack
writer is untouched and tie behavior remains native. Verify cap and
stream-reset assumptions directly against c.encode.

This is pricing in-memory bytes that have already been sampled, not
the write path. Both dictionary records remain included in pricing.
