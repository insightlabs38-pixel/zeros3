# 152: Avoid copying verified remote bundle prefix into trailer window

DF38/F23-I007 managed backup/remote verification. Exact owner DF139 `8c8941471b643db3f833a6246fb3f0795041c396`, engine `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`. Native full-object verifier used a 1MiB rolling buffer to retain potential trailer bytes while SHA-256 hashed every payload byte. The remote stream already verifies exactly the declared length before its caller reads the final suffix. Skip only the known prefix's *copy into trailer scratch*, still hash every byte independently, require the same complete exact stream and identical trailer/member validation. Each retry writer freshly initializes hash and skip, no prior proof reuse. No representation or remote format change.

Three genuine native bundles of two actual cold packs built from unique real CLDR/ELF records, native local offloadObject and sidecar inventory, actual owned S3 loopback server without external credentials. Native verified complete readbacks at each creation, independent complete bundle byte hash and exact final suffix when feeding real 8/32/256 KiB chunks. Four same-binary rotating paired calls to full native verifier versus exact previous ring helper, each GET and full object bytes identical. Body sizes: 525,224 / 8,397,707 / 33,589,646 B.

| Actual bundle | Previous median wall ms | Candidate | Previous process CPU ms | Candidate |
|---|---:|---:|---:|---:|
| 0.525MB | 1.55 | 1.07 | 1.57 | 1.23 |
| 8.398MB | 14.47 | 15.30 | 22.24 | 21.23 |
| 33.59MB | 56.02 | 40.37 | 84.66 | 63.47 |

Largest actual owned local stream median ~28% wall and 25% CPU reduction; small/mid timings noisy. No change in actual one GET and full bytes each verification. Large in-memory leaf probes avoid ~32.5MB prefix copy for 33.59MB object; ring full-tail access in the old leaf wraps and may allocate an extra 1MiB (2.10→1.05MB total alloc for forced full-window materialization). Native trailer usually asks far fewer bytes, so the latter is not a native allocation result. Leaf elapsed mixed by chunk and noise. All actual streams, full SHA and member sets exact. No real provider/network claims. Ordinary interrupted-writer reset is checked without weakening the existing stream exact length check.

Reproduce Go 1.27 exact pinned engine and independent patch, code here; ZEROS3_LZRC131_ROOT input root in source.sha256. `go test zeros3.go zeros3_backlog_heat93_test.go zeros3_backlog_bundle152_test.go zeros3_backlog_bundle152_reset_test.go -run '^TestBacklogBundle152(Reset)?$' -v`. Entire native proof remains intact; no cumulative integration.

Accepted independently. Full actual native bundle sizes and reset pass ordinary and strict-retire; targeted race covers reset and two real native bundle sizes (0.525/8.398 MB), not the 33.59MB race lane. Compiled producer identity and byte-identical independent replay pass (blob d8372b30d592ff389cc1f0d7e08029429d1e822d). No complete campaign gate claimed.
