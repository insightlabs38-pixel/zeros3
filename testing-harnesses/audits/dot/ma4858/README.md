# MA4858: qualified root-hinted snapshot row reservation
One clean stamp on pristine DF123/124, standalone forward/inverse.
For 4,096–32,768 declared rows, reserve only when the already hashed
page root agrees and the normal walk has actually checked 1,024 rows.
The hint decides capacity only. All order, tree, count, and portable
identity checks still run; no disk or response format change.

Nine groups each normal/race passed, including exact signed and
portable bytes at both guard boundaries and just outside them,
early mismatched count, a later missing leaf with a matching root,
existing signed restore differential and witness/session controls.
Three focused retire-all groups and Linux amd64/arm64 passed; exact
forward and inverse verified. No skipped owner groups or upstream merge.

[Independent memory evidence](../ma4852/RESULT.md) is about 7.9 MB
less allocation for 24,000 rows, without a stable wide latency win.
A matching root can still lead to a bounded reserve before a later
page fails; that page remains an error. Integrate from this exact
owner with one producer stamp, not by stacking stamped patches;
a future decoded-page memo trial touches the same walker.
