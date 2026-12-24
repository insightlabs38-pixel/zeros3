# DF175 held-out plan (written before any of this data was fetched; engine frozen at the commit that adds this file)

Development used golang.org/x/tools v0.51-v0.54 only. `code/ci.sh`: each job starts on an empty local cache, `go vet ./...`,
against a server that has the caches of the versions before. Arms: none; archive (whole cache as tar.zst, one PUT, as CI caches do);
objects (a GOCACHEPROG with one S3 object per action and per output); gocache. Order alternates by version. Links: 20 ms, 100 Mbit/s and 5 ms, 1 Gbit/s.

- **A**, many packages: github.com/caddyserver/caddy/v2, v2.11.6 seeds, v2.11.7 and v2.11.8 timed, both links.
- **B**, adverse, nothing to reuse: github.com/prometheus/client_golang v1.23.0 against an empty cache (SEED0=1), slow link.
- **C**, adverse, one huge package: this repository at 5eca37281 (seed), 11517b73 (timed), `go vet .`, slow link.
- At rest: store bytes after A, and after an offline `repack -apply` of a copy.

Expected (medians of what is timed):
1. A, slow link: wall at most 0.75 of archive and 0.6 of objects. Fast link: at most 0.95 of archive and 0.8 of objects.
2. A: bytes sent at most 0.35 of archive's; store at most 0.8 of archive's.
3. B: wall at most 1.10 of none, client CPU at most 1.10.
4. C: not worse than 1.05 of none; no claim against archive.
5. Every arm's vet output equals none's.
