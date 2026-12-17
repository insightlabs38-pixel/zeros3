# MA4998 candidate: bound protected-root union input lifetime

MA4994 screens finished union output. The collector also retains every
decoded root array until it has validated all the root manifests. Study
a separate in-order tiered merge after each complete, registry-bound root
is accepted. Only immutable verified entries enter the union. Stable
earliest-root size must remain identical across overlapping runs; later
corrupt/missing roots still fail closed before deletion. A single exact
duplicate check at ingestion may avoid retaining a second identical run.

Compare current all-root retention, duplicate-run coalescing and balanced
pair merges under many identical roots, changing backups, disjoint roots,
mixed single/bundle kinds and different legitimate size metadata in the
merge model. Track peak live rows, total writes and comparison costs, not
only returned capacity. Preserve all full-body and registry-binding checks;
an eager merge hazard is added work on a later verification failure. No
source patch selected until MA4994 measurements and independent real
signed backup/collection holdouts justify it.
