# Reproduce LR22
Use Linux amd64, Go 1.27.0, Git, Python 3 and the verified unmodified DF37 source at `d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356`. Keep the LR21 and LR22 audit folders as siblings from `audit/dot`. Use Git histories with at least the last 195 relevant first-parent entries for ZeroS3 at DF37 and 130 each for Redis and jq at the pins below.

    bash LR22/code/run.sh /path/to/DF37 /path/to/ZeroS3-git /path/to/Redis-git /path/to/jq-git ./lr22-results

The stock-only harness copies into disposable scratch and uses ordinary local temporary stores through Go tests. It never edits the receiver's source checkout or an existing data directory. See LR21 for pinned histories: Redis `ff28c55fcc15a84016b2e5571713406d09b8fc01`. New jq `2b0e51cfb1cc8b6608c0caf4aab299944317a99f` is frozen with the exact 24 tree-file receipts. The freeze SHA `d20cbd63964689cfd361b60defa5439c9201eeca` was verified before executing jq. `raw/freeze.sha256` uses the harness's work paths; `fixtures/holdout/receipts.tsv` there corresponds to `fixtures/jq-receipts.tsv` in Git. No raw corpora, paper binaries, compiled code or credentials are published.

`code/cleanup_test.go` is the scored native experiment. `code/budget_test.go` is the separately labeled post-freeze diagnostic. `code/retention_test.go` preserves the snapshot-only old root and deliberately resolves its packing-aware manifest using the exact descriptor hash. Falling back to a loose filename alone is not valid for a packed manifest. The timing fields are for debugging, not performance claims.
