# DF222 ideas (beyond the mission)

- Carry the Go checksum database's answers: the lookups and tiles that `go` cached in `cache/download/sumdb/` as members, served under `/go/sumdb/sum.golang.org/`. go would then verify the
  database's signatures itself, offline, with GOSUMDB on; the set would vouch for nothing new. Needs tiles for the tree size each lookup names.
- A signed envelope (DSSE) around zeros3/statement.json with a key the owner holds, so that a consumer checks provenance and not only bytes.
- More ecosystems on the same head: Cargo's sparse index (`index.crates.io` layout, `.crate` by SHA-256) and npm tarballs with `integrity` from package-lock.json; both are a directory a client reads.
- PEP 440 equivalence of versions and PEP 643 metadata of source distributions, so that `==1.0` finds `1.0.0` and sdists get `.metadata` too.
