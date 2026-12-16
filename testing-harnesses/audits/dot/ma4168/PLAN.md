# MA4168: stop materializing unused names and off-range model operations

The model partial decoder validates a full recipe before issuing reads, but
materializes every operation and every tensor-name string, even though a small
range reads only a handful of operations and doesn't use any names. Compare
unchanged, names omitted, and names+off-range operations omitted. Preserve full
recipe validation and aggregate charged recipe bytes and operation count. Keep
full decode and catalog lookups unchanged. Include wide signed controls, exact
source-read traces and bad-tail/low-budget refusal before I/O. Measure repeated
1/64/4KiB and wide signed requests on three pinned public randomized
Safetensors fixtures; no executable artifacts are used.
