# Reproduce DF27

Linux amd64, Go 1.27.0, Python 3.11+. Corpora stay outside Git.

```sh
w=/tmp/df27; mkdir -p $w
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/df20     # DF20 histories, SHA-256 checked
go test -c -o $w/cand.test .

# Correctness (also in the root suite)
go test -count=1 -run '^Test(DF27|F7Feature|F8Remote)' .

# Lifecycle lanes: 2 sets x 5 policies, one at a time on an idle host (rows: raw/lifecycle.jsonl)
testing-harnesses/deep-frontier/DF27/lanes.sh $w/cand.test $w/df20 testing-harnesses/deep-frontier/DF27/raw lifecycle
# Foreground lanes (rows: raw/foreground.jsonl)
testing-harnesses/deep-frontier/DF27/lanes.sh $w/cand.test $w/df20 testing-harnesses/deep-frontier/DF27/raw foreground
python3 -I testing-harnesses/deep-frontier/DF27/summarize.py testing-harnesses/deep-frontier/DF27/raw
```

A live server with the scheduler:

```sh
zeros3 serve -store /srv/zeros3 -maintenance optimize -maintenance-interval 1h \
  -optimize-settle 10m -optimize-max-delay 1h -optimize-work-mib 256 [-background-yield adaptive]
curl ... /_zeros3/v1/maintenance     # "optimize": pending families, oldest pending age, slices, last slice
```
