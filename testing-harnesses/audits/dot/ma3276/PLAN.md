# MA3276: Clean flat body-proof scheduling with no redundant job field

MA3272 priced a trial prepass. In the sole production caller, collect
whether any loaded record declares a base while the caller already
loads the records. Skip the graph/order allocation entirely for flat
sets. Remove the dead first-base field in each local job; DF97 already
uses the actual Bases list. Any declaration uses the same graph and a
failed record load still reaches normal verification.

Require actual flat pins, a removed record and exact incumbent issues
at multiple budgets/worker counts; the owner's multi-base/deep-delta
tests must remain unchanged. Require both Linux builds and an exact
inverse. No change to proof contents, verification budget or payload.
