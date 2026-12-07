# MA461: don't initialize a sequence model beyond the end of a seek
**Large win for one precise currently served shape.** When a read starts in a raw Zstandard block but only later blocks in the frame use the sequence model, the old engine eagerly allocates the model and may load its window. Inspect only the segments the current range will actually rebuild.

- On a mixed native scratch object, a byte-exact 4 KiB raw-only range allocated 29.8 MB→1.64 MB with existing reach metadata, and 39.5 MB→1.65 MB with full-window fallback. These are cumulative Go allocation bytes per read, not peak RSS.
- Reach on: cold plaintext unchanged at 262,144 B. Reach off: cold plaintext fell 1,187,840→262,144 B. Raw-only uses zero model unit bytes.
- Cross-model and model-only range controls stayed exact with both modes and unchanged plaintext/units. Warm raw-only elapsed time moved lower in both processes; do not extrapolate timing from a mixed fixture and virtualized host.
- Parent `5c28820eead7f5248225849c8c23af1a99b3262227c8e6d57614d5a0252d08ac`; bounded `a5f533adaba25d571b3da241b044e82d612b4a44137dcb31bad3c2`. Active follow-up: authentic served shapes and full native checkpoint tests plus race/vet before selection.

Reproduce using the signed curl-8.23.0 plaintext fixture from MA455. Write bytes [0,524288), Python random.Random(461).randbytes(524288), then bytes [524288,2097152), and compress with zstd 1.5.7 -3 -T1. Verify fixtures.sha256. Add ma461_seek_model_test.go and use the repository's native seek fixture helpers. Set MA461_INPUT to the exact mixed.zst path and run `go test -run '^TestMA461SeekModel$' -benchtime=100ms -v -count=1` in A/B and B/A processes.
