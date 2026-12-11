# MA1237: overlap part preparation for a known key

MA1234's ReaderAt test removed 44% of loopback process allocation, but
its whole+part pre-pass cost 2.1× in median elapsed time and it did not
speed completion reliably. Isolate the scheduling question: with an
already-known object key, start ordinary multipart first, hash parts
in serial while accumulating the same whole-object digest, and submit
each part as soon as its digest is ready. Keep the original four-way
cap and use the exact same signed declarations and completion/readback.
Compare to precomputing all part digests with the same test transport.

Only use a loopback fixture; do not change engine or authenticate to
any external site. This is not applicable to bundles whose destination
key depends on a full-source digest unless that full digest is available
upfront. No retries, production memory bound, or reduced validation.
