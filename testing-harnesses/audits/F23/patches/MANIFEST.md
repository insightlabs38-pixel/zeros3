# F23 patches

Base: 3ab035dd3ea4498716bac3b1bdce51359120dfa5 (DF48 close), zeros3.go sha256 2c18b77d45148dcc95ff3a7a5575c85df0c8bb224b739b3a9a48f72df64cc87d.
Native zeros3.go patches, applied in order with `git apply`. Not merged anywhere; F23 has no authority to integrate.

| file | sha256 | +/- | scope | disposition |
|---|---|---|---|---|
| F23-P1-scan-windows.diff | a7214339dfdcbeb54edd1da9a0e78eb13e074e27f1e0ee27d454efaafdada13e | +145 -8 | uncached remote pack scans read 8 MiB windows (`remoteScanWindow`), next window in flight, cancel and wait on close/seek/error; `remoteBody.readAt` takes a context; verify's header pass streams remote packs forward | INTEGRATE_CANDIDATE |
| F23-P2-deep-lookahead.diff | 992e9282d8f671a6075fa9ce01c2ce77b41326af019197b71f3296862bacda1f | +66 -0 | verify -deep chunk pass plans `aheadBytes` of ranged reads ahead of the walk (`remoteDeepPrefetch`, default on) | INTEGRATE_CANDIDATE with P1 |
| F23-P3-pipelined-offload.diff | 10bc02bc8179d05334d07721795e124a53c639cc98bf8e3ef255e657cff8fc0a | +140 -25 | offline `remote offload` split into stage (upload, HEAD, readback) and publish (sidecar, stub, rename, syncDir); `remoteOffloadAhead` groups staged ahead. Ships **0 (off)**; every measurement labelled CAND used **1** | DEEPEN (default off until F24 H01/H15) |
| F23-P4-source-map.diff | e80308fedd0d21209f1e8f347cbcc8954fa4e904fed50c588fc7d4cdf9724260 | +50 -50 | renumbers the "Source map" block after P1-P3 so testing-harnesses/harness/toc_check (validate.sh fast) passes; comments only | with P1-P3 on 3ab035dd |
| F23-tests.diff | 909e6f96f1c126476332f27ef51712b3d9772d04cbf4e0d5b7e379ad5308d4a7 | +516 -0 | new zeros3_f23_scan_test.go (also given as a file) | with the patches |
| zeros3_f23_scan_test.go | 5e8efc865c7128eaf77c886e01f3c6c6a88dec53030b565c7900de4f6c1a56e0 | - | 9 tests: TestF23ScanWindow{RecallExactAndFewGets,Faults,SeekAndCancel}, TestF23DeepVerify{FewGetsAndExact,Faults}, TestF23ForwardReaderAnyOrder, TestF23OffloadPipelined{Exact,Crashes,EndpointFailure} | - |

zeros3.go after each step: P1 57f58255ee2ab488..., P1+P2 c6270bface6b819d..., P1+P2+P3 02cf0058c1f03419...,
P1-P4 128a509d5dae3b1e... (first 16 hex digits; full values with `sha256sum`).

## Apply checks (`git apply --check`)
- 3ab035dd: P1, P2, P3 each alone; P1-P3 in sequence; P4 after P1-P3; tests diff.
- research/next 5212a605 (DF49, active): P1, P2, P3 each alone and in sequence; tests diff. P4 does not
  apply there (DF49 moved the map); regenerate with `python3 -I code/tocfix.py <pre-patch zeros3.go> zeros3.go`.
- Applying alone is textual only. Built and measured: P1 scan only, P1, P1+P2 (dev screen), P1+P2+P3 with
  ahead 1 (CAND, holdout). P2 alone and P3 alone were not built.

## Tests on P1-P4 + tests (raw/tests)
- `go test -run 'TestF23|TestDF22Remote|TestDF31Offload'`: 15 PASS (targeted-p123.txt; P4 is comments only).
- `go test -race`: TestF23 and TestDF22Remote PASS except TestF23OffloadPipelinedCrashes, which the race
  detector failed (race-p123.txt): its crash hook was a global the in-process endpoint also reads while it
  drains a cancelled upload. The test now arms the hook atomically and resets it after the endpoint closes;
  the race rerun of the offload tests (race-p3-after-testfix.txt) and the plain rerun PASS. The engine code
  of P3 waits for every staged goroutine on every exit, panics included.
- go vet and gofmt clean. `scripts/validate.sh fast`: FAIL on P1-P3 alone (stale source map,
  validate-fast-p123.txt), PASS with P4 (validate-fast-p1234.txt, 312 s).
- NOT RUN: root-qualify, authority, authority-race, fuzz, milestone multi-lane, t1run race, any build on
  5212a605 (DECISIONS.md lists the commands).

## Limits
- Plain HTTP over loopback through a shaping proxy; no TLS, real provider, WAN loss or slow start.
- P1 adds up to two 8 MiB windows per scanning file (holdout recall RSS 23 -> 43 MiB, scrub 29 -> 64 MiB).
- P3 crash states: up to ahead+1 uploaded, verified objects without sidecar or stub; `remote collect`
  removes them (tests); orphan multipart uploads after a crash mid-part are untested (F24 H15).
