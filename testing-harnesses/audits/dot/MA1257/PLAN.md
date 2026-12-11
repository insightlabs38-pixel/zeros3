# MA1257: qualify one-pass buffering for a single native pack PUT

Use the exact bytes already needed for a <=16 MiB single-pack PUT
for the initial source proof as well. Supply the SHA of that same
owned buffer to the existing request loop. Keep credentials,
attempts, deadline, queue, status handling, counters, HEAD/full
readback, and stub publication. Do not touch bundled or multipart
source preparation. Prove single, bundled and multipart lanes
using the normal offload/recall and signed reopens, and preserve
producer keys and both Linux builds. No ReaderAt production path.
