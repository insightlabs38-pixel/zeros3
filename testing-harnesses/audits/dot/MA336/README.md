# MA336: bounded capacity for actual full descriptor receives
Apply LR182's counted slice hint in v1 and native batch descriptor decoding. Payloads smaller than 32 KiB stay on the old path; this deliberately leaves the small allocation-only result unselected. The raw text is only a bounded hint: all contents, null/empty/omitted/duplicate fields, exact error results, and downstream normalization and digest-length checks still use stock semantics. No format or serialized bytes change.

- Exact branch tests include 96 typed/noncanonical/malformed partial-result comparisons, all passed. The sender and receiver remain independent, and the hint makes no semantic assumption about field text.
- Signed mixed native window (12 equivalent objects ×4,096 rows plus one successful conditional publication): cumulative allocations were **59.29–59.32→54.02–56.03 MB** across three launch rounds. Repeated stock ranged 57.34–59.32 MB; exact counters and zero CAS upload. Live heap at the instrumented commit checkpoint unchanged within noise. No reliable whole window time claim; the separate LR182 decoder-local measurements retain their own scope.

Native/v1/retained/stock fallback targeted race passed; standalone vet/build passed.
