# MA4874: both catalog improvements in a single qualified carry

One producer stamp on pristine DF123/124. This forward/inverse replaces
the two separate stamped forwards MA4846 and MA4868. The warm path
shares only scratch within a scan; the cold list path may reuse decoded
page fields after fresh SHA, with bounded early admission. The
scratch and decoded cache do not share underlying buffers or validation
solely by pointer. Existing point summary and non-catalog behavior,
on-disk format, and the order of refusals remain unchanged.

Twelve ordinary and twelve race groups passed, combining exact warm,
cold, mixed, late, and concurrent signed listings, warm memo/graph/root
checks, current page changes, probe states, and variable-length scratch
bounds. Three focused retire-all groups, both Linux builds, and exact
forward/inverse reconstruction passed. Patch and binaries independently
matched the saved SHA receipts. No upstream merge.

The [warm](../ma4840/RESULT.md) and [mixed cold](../ma4862/RESULT.md)
experiments quantify different scopes. This composition qualifies the
joint behavior; it does not add percent gains together. MA4858 changes
the same metadata walker and is not part of this composition.
