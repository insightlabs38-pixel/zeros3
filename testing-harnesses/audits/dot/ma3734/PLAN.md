# MA3734: clean cold ZIP skeleton borrowing candidate

Build on the immutable DF106/107 close. On a cold sub-64 KiB compressed
request only, borrow the first checked clipped predictive skeleton instead
of re-parsing it inside its seeker. Do not retain a pointer in the table,
do not use it for other segments, do not change seek cache admission,
and leave original parser, output checks and whole ZIP behavior intact.

Qualify only after MA3720's native ordinary/race pass. Confirm actual
cold, warm and raw witnesses, exact authentic wheel clips, authority
signed ZIP ranges, and existing learned/stored index validation.
No timing recommendation: MA3720 is the allocation evidence, with mixed
time. Preserve a clean optional patch, exact reapplication, inverse,
producer stamp and both Linux builds.
