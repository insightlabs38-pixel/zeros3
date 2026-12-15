# MA3862: finish MA3832 without replaying completed cases
The initial focus selector contained a redundant Test prefix for the
producer case. Keep the successful focus and race receipts for exact
Git replay. Add a separately selected read-only producer identity test,
both cross-builds and exact forward/inverse checks. No candidate source
change and no relaxed gate.
