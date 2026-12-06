# Reproduce LR151

Base MA229 SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Use the confirmed fixture/pack files from LR150, MA231's cutover
file, MA232's locator log test, and ONE LR151 variant at a time.
Save .go.txt files as the corresponding Go tests. Go 1.27, two
pinned CPUs, GOMAXPROCS=2, GOGC=73 and ext4 TMPDIR.

```sh
go test -v -count=1 -run '^TestLR151BoundedRegistryReplay$' zeros3.go \
  lr150_fixtures_test.go lr150_pack_test.go ma231_cutover_test.go \
  ma232_log_test.go lr151_checkpoint_test.go
```
Substitute lr151_guard_test.go or lr151_envelope_test.go for the
follow-up. Modes 0/5 duplicate stock, 1 full prefix, 2/3/4 fixed
8/32/128, 6 matched flat parser, 7 adaptive byte guard. Initial
sample has modes 0–5 only. Case timings exclude checkpoint write
cost, which is reported in logical bytes across the fixture.
The anchor descriptor is trusted input in this lab, not already
committed as a production checkpoint root.
