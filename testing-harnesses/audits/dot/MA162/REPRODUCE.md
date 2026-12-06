# Reproduce MA162

Use the detached DF44 package plus the cumulative selected patches through
MA161 (086c09c5649e16dca380d9fd71ec85b79707d8f4965c589f8efe3aa063f30bea).
Run with Go 1.27, GOMAXPROCS=2, GOFLAGS='-p=1 -buildvcs=false' and GOGC=73.
Keep baseline and the timed source copies outside the checkout.

- First panel: generate scratch zeros3.go with `python3 code/gen.py BASE test`
  then gofmt. In a temporary module with the original go.mod, add
  code/panel_test.go and code/wrappers_test.go and run TestMA162ListPanel.
  Bits 1/2/4/8 are projection/XML sizing/cursor reuse/uncapped handle.
- Holdout: apply patches/holdout-gates.patch to that formatted scratch
  binary source, then replace panel_test.go with code/holdout_test.go.fixture.
  MA162LIST arm 17 is projection + 16-entry handle gate; arm 19 adds XML
  sizing (selected); arm 33 uses a 4-entry gate; 49 accepts either.
  The holdout adds loose binary, interleaved multi-pack names, and 8/16-entry
  pages. Exact response checks include prefix, delimiter, URL encoding and
  no results. Under the requested pin mask, rotate arms by rep+offset.
- Apply selected.patch directly to the original baseline (not the test
  variant) and copy only code/qualification_test.go into the full prepared
  native suite. As in LR99, use earlier audit test-only compatibility
  edits for the cumulative closed DF44 source.

The holdout transcript is split into raw/holdout-*.log in lexical order.
