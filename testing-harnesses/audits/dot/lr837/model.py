"""Representation accounting, not measured Go heap or peak RSS."""
from itertools import product
import json
# Estimates omit headers, alignment/reservation, caller retention and runtime state.
scenarios=[]
for n,m in product([64,1024,16384,327680],[1,16,128]):
    # fixed digest/length binary record; owning Go chunkRef is string header + int64
    row=36
    textual=24+64
    scenarios.append(dict(refs=n,manifests=m,
        one_verified_wire_frame=n*row,
        owning_digest_references=n*textual,
        avoidable_cumulative_refs=n*m*textual,
        no_materialized_rows_additional_reference_bytes=0))
# Fully exact output for supported order follows actual typed rows: preserve digest
# bytes, occurrences, and length and produce owning views only on demand.
assert len(scenarios)==12
print(json.dumps(scenarios,indent=2))
