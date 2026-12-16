# MA4364: range dispatch and split-page copying, DF117/118

Pinned integration ad28b485ba392d39b0d001ebfde469ff54dc1ed3,
engine b63eed58c66386e6246ed503663f5459e3a4c486 (read-only).
Compare the untouched reader with separate guards for unnecessary
prefetch-ID construction and clipping a validated split page
without rebuilding its excluded four-byte header. Authentication,
source bytes, prefetch sequences, writer boundaries and header
validation are unchanged. Test raw SQLite overflow pages and a
geometry control; compare declared hot-path allocations on local
component source. This is not a signed HTTP or physical I/O claim.
