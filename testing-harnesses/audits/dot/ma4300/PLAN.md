# MA4300: qualify only bounded LIST manifest scratch reuse

MA4292 found that page-local FD retention collapses acquisitions only
for dense placement, while scratch-only reduces allocations for both
dense and interleaved layouts without changing FD lifetime or data
authentication. Take the latter alone. Reuse existing pack decoder
scratch during metadata assembly, trim it over 256 KiB, and release
before success or error response writes. Keep per-entry FD close,
manifest-cache non-insertion and validation exactly as before.

Compare exact signed XML to the incumbent implementation over real
packed dense/spread/short and two empty/delimiter controls. Verify the
actual scratch trim with an oversized pre-existing buffer, byte-for-byte
verified creation time, and that no serving descriptor survives the
manifest call or first response write. Ordinary/race, both Linux
targets and exact forward/inverse. No timer or release claim from this
isolated change.
