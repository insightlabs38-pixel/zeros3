# MA3690: qualify request-private scratch only for whole ZIP reads

MA3668 separated plaintext-ring storage and serial feed
allocations. Keep both for large-enough whole ZIP replays,
where the SQLGlot, Pydantic Core and native archive controls
benefited. Don't route interior ranges through new leasing
and don't create a pool for fewer than eight overlapped
segments. Reuse remains request-local, caps and checks stay
the same, and no map/header/table format changes.

Test exact public signed full/partial reads over optimized
real structural records, reuse old stored/learned integrity
controls, race and both native Linux architecture builds.
