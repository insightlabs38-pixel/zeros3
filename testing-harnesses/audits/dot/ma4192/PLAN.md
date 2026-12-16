# MA4192: price flattening while an older sibling still pins shared bases

MA4166's rewrite happens after all predecessors retire. Keep the immediately
previous object live on the same three exact checkpoint sequences and
compare the same strict policy with or without rewriting the newest optional
root in place. Count genuinely shared stored components before and after
offline collection. Verify signed whole and scattered reads for both
objects after reopen; do not infer dead base bytes from namespace expiry
alone. When a sibling independently keeps a shared dependency, record
whether a rewrite increases physical retention despite saving newest read work.
No default policy or online inference.
