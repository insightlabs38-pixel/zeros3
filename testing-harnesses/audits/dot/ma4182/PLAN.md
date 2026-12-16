# MA4182: independently qualify omitting unused model names in range reads

MA4168 independently tests names and operation materialization.
Select only the less complex names factor if all exact source/charge
rows match. Parse every name owner, size, boundary and trailing byte,
but do not allocate strings or a names list for a serving range.
Catalog, full decode and other recipe callers retain their original
parsed names. No skipping validation, no source geometry or work-budget
change, no coalesced no-op or model format change. Pristine DF110/111,
one producer stamp, deterministic signed holdouts, malformed recipe
and exhausted work tests, both Linux builds and exact inverse.
