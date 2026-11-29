# DF6 reproduction

The [manifest](fixtures.tsv) pins original public Arch Linux Archive
package streams. Place them under the named split and family directories
without re-encoding. This first probe uses reference Zstandard CLI 1.5.7.

```sh
GOMAXPROCS=2 ZEROS3_DF6_DEVELOPMENT=/path/to/dev go test -v -count=1 \
  -run '^TestDF6NativeParsePanel$' -timeout 5m .
```

The wide diagnostic analysis bounds emitted plaintext. The test-level
projection and standalone layout readouts are development observations.
The main native intake retains the original size and window limits.
