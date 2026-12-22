# DF128 state

- Status: DF128_READY. Contributor slot 1 of group DF128/DF129/DF130/DF131. DF131 merges, qualifies and publishes.
- Owner token df128-05f69faa7930: lease released 2026-12-22T11:59:28Z, renewal stopped. This branch stays as it is for DF131.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c, engine blob ca0edac998909567477b4650ad6cd5f43342c2dd.
- Candidate engine blob (zeros3.go): f36aade0a364121a34ac56913f7b2b636b6e1fee, commit 35e038f9f. Later commits are receipts and report only.
- The focused suites (normal, retire-all), race and the second held-out set ran on this engine. The first held-out set found a
  regression on an earlier freeze; it is fixed and that set counts as development data (README.md).
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF131: section index and producer sums on the combined tree, then the gates.
- Nothing pending here. Limits and interfaces are in README.md, further work in IDEAS.md.
