# MA211 active correction
The preregistered lazy-dictionary drafts incorrectly referenced dict.strs
when constructing the next in-memory generation in the zero-overlay
case. Stock passed and the draft failed in native/history tests, so the
draft was never selected. Now use finalized meta.Strings in both fields;
the old generation's slice is immutable and cloned when a new ID is
needed. Corrected both-arm passed native historical version ordering,
payload bytes, exact missing-key error and previous-generation retention
under race. Holdout whole-generation measurements continue. Exact
go writer calls are metered in the lab; ptrace is not available here.
