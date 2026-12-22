# DF129 state

- Status: DF129_READY. Contributor slot 2 of group DF128/DF129/DF130/DF131. The integrator DF131 merges, qualifies and publishes.
- Owner token df129-cd19d943aa95: lease released, renewal stopped. This branch stays as it is for DF131.
- Baseline pin: research/next 16e2c0091e15e3f84b175f8d3c3f247f2bf6212c, engine blob ca0edac998909567477b4650ad6cd5f43342c2dd.
- Candidate engine blob (zeros3.go): b8748fc2856efb85b4556eaaae33b69b2c9cb6de, commit b88eef556. All results of the second held-out set, the server
  A/B and the suites are from this blob. Later commits change only testing-harnesses/deep-frontier/DF129.
- Not run, by contract: validate.sh fast and authority, or any other blanket gate.
- Remaining for DF131: regenerate the source map and producer sums on the combined tree, then the gates. Watch maintenance CPU:
  it was 9% higher in the server A/B, although lower in the lab.
- Nothing pending here. Limits and open observations are in README.md, further work in IDEAS.md.
