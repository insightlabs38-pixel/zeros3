# Reproduce MA244

Lab .go.txt tests: apply observe-lab.patch to selected MA239 source `9d559786c0ee85c193796f42d32a27532a2631550597b73d3772ddd299e4938b`. Run the fixture via MA244_GIT_TREES and [MA228](../MA228/REPRODUCE.md).
```sh
go test -v -count=1 -run '^TestMA244LeafDecodeMatrix$' zeros3.go lr153_data_test.go ma244_decoder_test.go
```
Selected patch applies instead to MA242 source `2559bc97cda5fbe1a2afc8f9d3ae18f2930a3fc7f2b579dbbbc5a12120b30077`. Copy original DF46 root tests and testdata, inherited MA229/MA242 tests and this unit's exact fuzz test (strip .txt on copied source). Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR. Export MA242_GIT_TREES for inherited tests. The exact selectors are the top-level test names in raw files. The race rerun used -vet=off after separate ordinary Go vet.
```sh
go test -run '^$' -fuzz '^FuzzMA244ExactMetadataPage$' -fuzztime=15s -parallel=2
go build zeros3.go
go vet zeros3.go
```
Use archive SHA256SUMS before assembling the parts.
