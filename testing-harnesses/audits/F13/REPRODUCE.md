# F13 reproduction

Host used: 4 vCPU Intel Xeon 2.10 GHz container, ext4 (st_blocks of 4 KiB),
go1.27.0 linux/amd64, Python 3.13. Wall times below are this host's.

## Sources

```sh
git -C <repo> worktree add --detach /tmp/src-e8e86c5 e8e86c5
# External sources pinned for CONTRACTS.md (go proxy, npm, PyPI; github.com was unreachable)
export GOMODCACHE=$PWD/gomod GOFLAGS=-mod=mod
for m in github.com/restic/chunker@v0.4.0 github.com/restic/restic@v0.20.0 \
  github.com/kopia/kopia@v0.23.1 github.com/folbricht/desync@v1.1.5 \
  github.com/containerd/stargz-snapshotter/estargz@v0.16.3 \
  github.com/awslabs/soci-snapshotter@v0.16.1 \
  github.com/minio/minio@v0.0.0-20250907161309-07c3a429bfed; do go mod download -json $m; done
curl -O https://files.pythonhosted.org/packages/62/5b/aec6c069840f64f744d661c5eea1c648d407bebb836b2e12d8a3b9939bb4/borgbackup-1.4.5.tar.gz
echo "4f9a5fe584c504b15485841236750dea16aa7cd2ddbc4a594e9d2ce5c49c4508  borgbackup-1.4.5.tar.gz" | sha256sum -c
curl -O https://registry.npmjs.org/cppzst/-/cppzst-2.0.12.tgz   # zstd seekable_format spec inside
curl -o xet_chunking.md https://huggingface.co/docs/xet/chunking.md
curl -o xet_dedup.md https://huggingface.co/docs/xet/deduplication.md
```

Check each npm tarball against the registry's `dist.integrity` (sha512)
before use; caniuse-db 1.0.30001829 and typescript 5.9.3 feed P1.

## P1 pilot (engine encoder, verbatim decoder copy)

```sh
IN=$PWD/inputs
code/mk_inputs.sh <npm dir> /tmp/src-e8e86c5/zeros3.go $IN
python3 -I code/mk_sqlite.py $IN/caniuse_data.json $IN/caniuse_support.sqlite
F13=$PWD; (cd $IN && sha256sum -c $F13/raw/INPUTS.sha256)   # libpython and vet match only on the same image
code/gen_trace_decoder.sh /tmp/src-e8e86c5
cp code/zeros3_f13_prefix_test.go /tmp/src-e8e86c5/
cd /tmp/src-e8e86c5
F13_INPUTS=$IN F13_OUT=p1_fixed.jsonl go test -run TestF13PrefixFrontier -count=1 -timeout 2h .   # 70 s here
F13_INPUTS=$IN F13_OUT=p1_cdc.jsonl F13_BLOCKS=32,64,128,256 F13_MODES=self F13_LAYOUT=cdc \
  go test -run TestF13PrefixFrontier -count=1 -timeout 2h .                                       # 26 s here
python3 -I code/p1_frontier.py p1_fixed.jsonl --json p1_fixed_rows.json
python3 -I code/p1_frontier.py p1_cdc.jsonl --json p1_cdc_rows.json
```

The test fails if any block's full decode differs from its input or any
truncated-stream prefix decode differs from the input prefix. Expected:
raw/p1/*_summary.txt; p1_cdc.jsonl sha256 9aafbc7d7bb4a8818863d64f1edd09980a770bc92b49e99a3917a32419a9b811
(the JSONL order depends on goroutine scheduling; the summaries do not).

## P2 economics

```sh
python3 -I code/p2_economics.py p1_cdc.jsonl --json p2_cdc.json   # prices: raw/p2/PRICES.md
```

## Claim audit

```sh
python3 -I code/claims_c19_backup.py /tmp/src-e8e86c5/testing-harnesses/competitive/c19/results/summary.jsonl
(cd /tmp/src-e8e86c5 && go build -o /tmp/f13-zeros3 .)
python3 -I code/empty_store_alloc.py /tmp/f13-zeros3 "$(mktemp -d)"
```

Outputs: raw/claims/. The empty-store figure depends on the filesystem's
directory block size (4 KiB here, as in C19's runs).
