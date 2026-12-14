# MA3019 · Repeat-aware reservation without late table migration

The prefix-based reservation failed when repeated rows gave way
to many distinct rows. Test a conservative, dithered scan across
the whole verified equal row list, not a prefix. Start with a
small map only when that scan sees fewer than 64 named digests;
never preallocate a second full-size map mid-query. Measure
equal unique, repeated, early/late phase changes, and ordinary
controls against the fused path, including a 65,536-row list
with only a short distinct tail. A repeated-lane win is not
enough if phase changes still regress. Never use the witness to
make any content or exact-count decision.
