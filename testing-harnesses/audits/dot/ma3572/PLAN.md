# Reuse multipart assembly packet buffers in their own ring slots
The exact pack decoder already supports verified private
scratch through packHandles. Borrow a ring slot's stored and
decoded buffers only during its own read and move them back
to that same slot before publishing the worker-ready signal.
Never share a worker's payload between successive in-flight
slots. Preserve reads and fallback ordering, payload length
validation, SHA/CRC/dictionary checks and unmodified loose
read allocations. Cap retained capacities, including failed
reads. Compare raw pack, compressed pack and loose inputs,
single-thread and real read-ahead controls, exact bytes,
manifests and existing signed completion/race coverage.
