# Reproduce LR14

Use Linux amd64, Go 1.27.0, Python 3 and the exact DF32 source commit in a local clone. Prepare the three authentic source archives go-1.tar.gz, kube-1.tar.gz and python-1.tar.gz from [LR8 release URLs](../LR8/DATASETS.tsv), with [LR13 original archive hashes](../LR13/raw/inputs.sha256). The replay uses only path names, with independently generated records. Names are ordered by a deterministic SHA-256 and held out in disjoint 4,096 and up-to-16,384 path pools; public CPython falls to 672 in the second pool, Go to 10,380, Kubernetes reaches 16,384.

    bash lab/reproduce.sh /path/to/clone /path/to/go /path/to/scratch /path/to/input-archives

The runner regenerates an instrumented lab copy of the stock traversal; no network parser is added, and the primary branch file stays unchanged. The frozen SHA list audits the fixture and implementation used in the primary holdout. CLI binaries, PDFs and temporary stores are not committed. The retrospective strong gzip/turnover cases are separately frozen.

The measured application wire total charges both endpoints and the same 32-byte response authenticator length. Conditional gzip is an independent reversible control. Case sizes and costs can be reconstructed from holdout-body.tsv and holdout-waves.tsv. The real signed side terminals are local native httptest servers with modeled RoundTripper latency, not WAN devices. The rate model conservatively treats aggregate bytes as sharing a rate; it does not reproduce transport queuing, cryptography CPU or packet headers. Proof construction costs on a separate transcript benchmark include safe decode and byte checks for each candidate; fresh and reused gzip are both reported.
