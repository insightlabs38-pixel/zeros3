# MA4216: stop copying and reparsing authenticated Parquet recipes

MA4110 separated presizing and single parse. This candidate goes one step
further: pass the existing immutable representation recipe head and its
authenticated member table directly into the standard validator. Use the
one validated structure for range, whole and reachability; no extra cache,
head/digest concatenation, or format change. Keep standalone serialized
recipe parsing and its output intact. Compare against the unmodified
adapter, including its second parse, on both wide multi-row-group files.
Measure parsing allocations separately from exact signed response and
whole/deep verify. Require the split-head count and trailing-byte guards.
Hold patch with one pristine producer stamp plus race/build/exact inverse.

Two test call sites still consume the serialized helper. Keep that
helper's name and return type; use the direct parsed sibling only for
production range, decode, and expand. The initial refused compile is
preserved; no previously successful tests need to be rerun.

The fixed adapter compiled and the producer identity passed. The
wide-file test could not find its manifest because the renamed helper
and wrapper disagreed on the environment variable. Keep that failed
fixture log and its successful producer check bound to the exact engine
and log hashes. Retry only the missing test on that exact stamped source.
