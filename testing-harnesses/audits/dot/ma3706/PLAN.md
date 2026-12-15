# MA3706: clean requested-bound STORED ZIP read-ahead

Carry the exact one-to-one endpoint rule from MA3694. Give
the existing locked reader the plaintext end of the requested
clip only when the last ZIP segment is STORED, not when it
is RAW or DEFLATE. The underlying read and proof remain
unchanged. Recheck cold native boundary, interior, trailing
and whole bytes, short-read no-output, original indexed
rewrite integrity/concurrent seek tests and both builds.
No archive or cache format change.
