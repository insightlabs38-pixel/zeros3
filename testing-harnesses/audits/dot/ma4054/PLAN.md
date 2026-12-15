# MA4054: exact frame allocation following the tensor planner profile

Two independent factors, then combined: (1) reserve the already sized frame envelope and assemble the
residual and literal lanes directly into their final wire buffer
rather than staging them in growing slices; (2) delay constructing replacement
residual operations until a literal actually has a matching
continuation. Preserve the same base accesses, residual search,
normalization of unchanged literals, stream order, frame
decisions, checksums and exact wire output. Compare actual
relocation fixtures plus the whole four-version tensor planner
and mixed-record holdout, with paired allocation/time, exact
options/state/journal and ordinary/race. Do not change any
compression threshold or optimize away authentication.
