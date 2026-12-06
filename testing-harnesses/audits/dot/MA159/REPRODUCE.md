# MA159

Use the MA158-selected source (636742b5…149d8) and Go 1.27.
The isolated fixture is generated through the existing V4 writer;
it contains deterministic object/history records from src/fixture_test.go,
not a real namespace backup. Copy proof.go and fixture_test.go
as an independent Go scratch package. For pipeline controls also
copy pipeline.go and replace fixture_test.go with
pipeline_test.go.fixture. For fused and dispatch tests replace
proof.go and pipeline.go with the corresponding fused fixtures and
add row.go. Only one copy of each production or test function at once.

Run TestMA159NamespaceProof, ideally pinned and with separate
GOMAXPROCS=2 and 4 measurements. The baseline byte/call count is
deduced from known page lengths plus the whole-file stream and footer;
the candidates count ReaderAt directly. Initial reads to parse the
trailer/directory are excluded, identically for all arms.

For native recovery tests apply selected.patch in a scratch
checkout with the baseline tests. Use error_test.go and the
dispatch or fused fixture as fixture_test.go; do not add the
isolated proof.go to that build. See TESTING.md for the exact set.
The full-open benchmark (open_test.go) instead builds with the
native engine and its minimal in-process test wrappers only.

For whole SharedOpen, use one fresh MA159_STORE directory and
build two test binaries (baseline and selected) with open_test.go.
Run TestMA159PrepareOpen once with the baseline, then alternate
binaries on TestMA159WarmOpen over that same immutable fixture.
The window contains startup only; checking the object and closing
the store happen outside the timed region.
