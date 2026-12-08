# Reproduce DF54

Linux amd64, Go 1.27.0, Python 3 with boto3. Corpora, binaries and stores stay outside Git.

```sh
w=/tmp/df54; mkdir -p $w/ext; D=testing-harnesses/deep-frontier
python3 -I $D/DF20/fetch.py $w/df20                         # development corpus (DF20 pins)
python3 -I $D/DF54/code/fetch54.py $w/h54 && mv $w/h54/manifest.tsv $w/h54.manifest.tsv   # holdout h54
git show 8d660e0d:zeros3.go > $w/base.go && (cd $w && CGO_ENABLED=0 go build -trimpath -o zeros3-base base.go)
CGO_ENABLED=0 go build -trimpath -o $w/zeros3-cand zeros3.go
# controls (verify the SHA-256 in raw/phaseA/hosts.txt before running)
#   restic 0.17.3: github.com/restic/restic/releases/download/v0.17.3/restic_0.17.3_linux_amd64.bz2
#   RustFS 1.0.6:  github.com/rustfs/rustfs/releases/download/1.0.6/rustfs-linux-x86_64-gnu-latest.zip

# Phase A: DF28 lane + controls, then the 14-epoch lifecycle lane
$D/DF54/code/phaseA.sh $w $w/zeros3-base $w/ext/rustfs $w/ext/restic $w/df20
$D/DF54/code/phaseA2.sh $w $w/zeros3-base $w/ext/rustfs $w/df20 base

# development screen (5 epochs) and the frozen holdout
DF54_EPOCHS=5 python3 $D/DF54/code/lifelane.py zeros3 $w/zeros3-cand $w/df20 $w/lw $w/screen.jsonl --online
$D/DF54/code/h54.sh $w $w/h54 $w/zeros3-base $w/zeros3-cand $w/h54out
python3 $D/DF54/code/rules54.py $w/h54out            # R1-R7 of FROZEN.md

# correctness
go test -count=1 -run '^TestDF54' .
```
The attribution labs copy `code/zeros3_df54lab_test.go.txt` to the repository root as `zeros3_df54lab_test.go`,
build with `go test -tags df54lab -c`, and delete it afterwards.
