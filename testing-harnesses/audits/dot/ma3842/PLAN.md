# MA3842: stop flat Concat eligibility at the right edge
MA3810 reuses the existing Concat range reader only for stored member
coverage. Its eligibility pass nevertheless walks the entire suffix,
even when a small early range has already ended. Valid Concat validates
nonnegative member lengths and a nonoverflowing exact sum; after the
end, later members cannot alter the overlapping-role answer.
Use checked actual Concat wire objects. Validate signed-independent
native exact early/late/whole clips, zero-length members, before/crossing
a legitimate derived member and coarse grouped eligibility. Price
isolated eligibility on small and wide reference rosters.
No parser/guard relaxation, wire format, or early speed claim yet.
