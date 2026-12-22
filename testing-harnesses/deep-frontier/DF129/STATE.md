# DF129 state

- Status: ACTIVE. Contributor slot 2 of group DF128/DF129/DF130/DF131. The integrator DF131 merges, qualifies and publishes.
- Owner token: df129-cd19d943aa95. Lease to 2026-12-22T14:01:28Z, renewed before expiry.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c (DF126_COMPLETE DF127_COMPLETE DF126_DF127_INTEGRATED, lease released),
  engine blob ca0edac998909567477b4650ad6cd5f43342c2dd. No recovery needed.
- Checkpoint: the first held-out set showed that the program price ignored the codec (LZRC decodes about 3x slower than DEFLATE). Fixed and frozen again, blob b8748fc2856efb85b4556eaaae33b69b2c9cb6de; that set is development data now. Second held-out set fixed in code/corpora.tsv before its fetch. Protocol unchanged; nothing is tuned after it.
- Remaining: affected suites (running), held-out runs, serving A/B, report.
