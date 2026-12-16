# MA4352: clean one-time URL response buffer reserve

Keep the existing response encoder and signatures. For sufficiently
large URL-encoded pages, if capacity may be short, count the
remaining key, prefix and delimiter output sizing once before
growing. Reject the old sampled sizing as a default.

Compared signed first/continuation pages to the frozen owner:
dense, sampled-only, off-sample, plain, short and absent-key shapes;
with and without delimiter and URL encoding. Normal/race, original
encoding regressions, both Linux builds and byte-exact inverse pass.
Recovery reused the completed producer stamp after a test-import fix.

MA4336 independently measured allocations down 44% on the escape
placement missed by sampling and 42% on dense escapes; short and
ordinary control allocations did not materially change. Not a
claim about how often production keys reach this path.
