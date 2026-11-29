# DF8 reproduction

Use the pinned original upstream bytes. Python's standard-library gzip
decoder provides an independent plaintext digest. Go's optimized
translator independently validates the original compressed output by
whole replay and exactly accounts for every bit.

```sh
df8=testing-harnesses/deep-frontier/DF8
python3 "$df8/fetch.py" development /tmp/df8-dev
GOMAXPROCS=2 ZEROS3_DF8_DEVELOPMENT=/tmp/df8-dev go test -v -count=1 \
  -run '^TestDF8DevelopmentCharacterization$' -timeout 4m .
```

Keep the separate confirmation corpus directory unopened for token
analysis until the comparison is frozen.
