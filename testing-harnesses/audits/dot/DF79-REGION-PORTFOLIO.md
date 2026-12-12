# DF79 region-aware planner audit

Read-only base: `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`;
engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. Audit
artifacts only, not a development-branch update.

- [MA1957 combined B7 patch](MA1957/): direct posting construction
  and feature workspaces, independently qualified. A single exact
  engine patch and one regenerated source stamp.
- [MA1950](MA1950/) and [MA1951](MA1951/): independently qualified
  components; benchmark evidence [MA1947](MA1947/) and [MA1948](MA1948/).
- [MA1952 key serialization](MA1952/): separate optional patch,
  exact plan and keys at a fixed domain but a one-time D/E cache
  namespace change under the existing producer guard.
- [MA1954 ranking](MA1954/) and [MA1956 zero spans](MA1956/):
  exact experiments, mixed CPU controls, no default changes.
- [LR620](LR620/), [LR621](LR621/) and [LR622](LR622/): historical
  slot reservation failed to improve bytes. First-trial caps saved
  trials but have a small encoded-byte and retained-root tradeoff.
  None is a whole-planner or packed-storage policy result.

Reproduce with `bash reproduce-df79-region.sh REPO AUDIT_REF
FRESH_WORK combined`, or `workspace` / `postings` for each
standalone. Use `--prepare-only` for exact source reconstruction.
