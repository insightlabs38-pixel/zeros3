# Reproduce DF25

Linux amd64, Go 1.27.0, Python 3.11+, about 2 GB of scratch space. Corpora stay outside Git.

```sh
w=/tmp/df25; mkdir -p $w/c/yq $w/c/bb $w/raw
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/df20
for v in 4.44.1 4.44.2 4.44.3 4.44.5; do curl -fsSL -o $w/c/yq/yq-$v https://github.com/mikefarah/yq/releases/download/v$v/yq_linux_amd64; done
curl -fsSL -o $w/c/bb/1.31.0-defconfig-multiarch-musl https://busybox.net/downloads/binaries/1.31.0-defconfig-multiarch-musl/busybox-x86_64
curl -fsSL -o $w/c/bb/1.35.0-x86_64-linux-musl https://busybox.net/downloads/binaries/1.35.0-x86_64-linux-musl/busybox
python3 -I testing-harnesses/deep-frontier/DF25/make_inputs.py $w/c $w/df20
(cd $w/c && sha256sum -c $OLDPWD/testing-harnesses/deep-frontier/DF25/panel.sha256 --quiet)

go build -o $w/zeros3 . && go test -c -tags df25bench,b6bench,b5locality,b1rangeexperiment -o $w/p.test .
export ZEROS3_B6_FX=$w/fx ZEROS3_B6_CORPUS=$w/c
D=mime-json,mime-tgz,mime-sqlite,grep-tar,grep-txz,ctl-rnd,yq-elf,ts-tgz,ts-js
H=can-json,can-tgz,can-sqlite,sed-tar,sed-txz,bb-elf
for F in $D $H; do
  ZEROS3_B6_FAMILIES=$F $w/p.test -test.run '^TestDF25Build$'
  ZEROS3_B6_FAMILIES=$F ZEROS3_B6_OUT=$w/raw/lanes.jsonl ZEROS3_B6_LANES=cdc,ex-mixed,def-mixed,ex-archive,def-archive,st-archive \
    $w/p.test -test.run '^TestDF25Lanes$' -test.v
done
for d in $w/fx/*/*; do Z=$w/zeros3 testing-harnesses/deep-frontier/DF25/cold.sh $d $w/cold/$(basename $(dirname $d))-$(basename $d); done | sed "s#$w/fx/##" > $w/raw/cold.txt
python3 -I testing-harnesses/deep-frontier/DF25/summarize.py $w/raw/cold.txt $w/raw/lanes.jsonl
ZEROS3_B5_COLD=1 ZEROS3_B6_FAMILIES=yq-elf,grep-tar,can-json,sed-tar ZEROS3_B6_LANES=cdc,ex-archive,def-archive ZEROS3_B6_OUT=$w/raw/signed.jsonl \
  $w/p.test -test.run '^TestDF25Signed$'      # root, for drop_caches
python3 -I testing-harnesses/deep-frontier/DF25/oracle.py     # reads $w/c (edit C= for another root)
ZEROS3_DF25_PAIRS=$w/c/yq/yq-4.44.1:$w/c/yq/yq-4.44.2 go test -tags df25bench -run TestDF25ResidualScreen -v .

# correctness (root suite)
go test -count=1 -run 'TestDF25|TestDF16' .
go test -run '^$' -fuzz '^FuzzDF25ResidualFrame$' -fuzztime 120s .
```
