# Resume only the DF103 audit frontier

Fetch `run-tools/recover-df9798.py`, its spec and the queue
manifest from the same verified immutable audit/dot reference.
Run that recoverer with the existing `--overlay` and
`--overlay-ref` arguments plus `--df103-only`. It restores the
DF103 runtime files and the exact cross-owner dependencies needed
for their tests, including the source map and phase runner.
The narrower 32-file runtime profile passed a local hash check
at this checkpoint; the DF103 native root is hydrated separately.

Then run `bash run-tools/resume-df103-current.sh`. The native
stage lock and successful phase fingerprints still apply.
Do not use this mode to recover the old DF99/100 measurement queue.
For that, use `--latest-owner` and its separate launcher.
