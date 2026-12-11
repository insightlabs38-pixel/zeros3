# Replaying a DF69/70 remote artifact

- Use a disposable clean checkout at `08fcb4bc81baa544ca6de6cd497847a66afe47a3`
  for a standalone patch. For an add-on, first apply the exact named
  predecessor. Never apply both forms of a portfolio.
- Check and apply with `patch --batch --fuzz=0 -p1`; compare the resulting
  source and any modified tests to the receipt's source pins. To port to
  a different upstream, regenerate the producer source stamp and rerun
  the affected checks instead of assuming the old SHA applies.
- On Go 1.27.0, use the affected test names from the artifact's runner
  in both normal and race modes. Copy the included receipt test files
  and the named pinned archives, verifying those assets before native
  replay. The fixture origin uses only authenticated loopback.
- Run no-CGO Linux amd64 and arm64 builds separately. An arm64 build on
  an amd64 host is not an arm64 runtime test.
- Benchmark only after the proof passes. Report output identity,
  client/receiver scope, logical file bytes, GET/PUT counts, active
  buffers and retained heap separately as applicable. Do not combine
  percentage improvements from independently measured variants.

Start with the [port guide](DF69-70-REMOTE-PORT-GUIDE.md). Keep the
[upload experiments](DF69-70-REMOTE-UPLOADS.md) separate from tested
port candidates and don't select an experimental cache/queue default
because a microbenchmark alone improved.
