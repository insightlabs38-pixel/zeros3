# MA1989 — whole remote verifier paired replay

MA1987, independently exercised on actual ZeroS3 packs and
bundles produced and fetched over the project's signed loopback
endpoint. The stock verifier runs alongside the patched verifier
in one Go package; both use four workers and the exact same signed
remote object inventory. Six alternating pairs per lane.

| Remote layout | GETs and wire bytes identical | Process allocation | Process CPU |
| --- | ---: | ---: | ---: |
| 12 ordinary packs | 12; 12,883,592 | 71.52 → 2.00 MB | 46.50 → 20.30 ms |
| 32 packs in five bundles | 5; 33,087,691 | 56.96 → 7.70 MB | 88.16 → 72.19 ms |

The patched arm used less CPU in all pairs: ratios 0.38–0.49
ordinary, 0.66–0.90 bundled. The receiver and verifier share a
process, so cumulative allocations include both. Identical wire
traffic includes every full SHA-verified body and the ordinary
bundle trailers. The results do not claim equivalent wall deltas
on a real network, or a whole-backup speedup.

Reproduction: pin the DF79 package and copy its stock zeros3.go
aside. Apply the exact patch from MA1987/ to the package copy.
Run generate.py with the patched source and the saved stock source
as arguments, add this test, then run
go test -short -v -run '^TestMA1989ManagedVerifyTailIntegration$' -count=1 .
