# MA3746: resolve the signed ZIP clip timing regression

MA3714's exact composed engine reduced large STORED reconstruction time
and allocations, but the separately optimized signed (mostly DEFLATE)
fixture had slower median short-range requests. In the first experiment
the candidate always ran in the middle and each shape had only two
requests per process. Do not claim a signed-path win.

Keep the exact attested stock/candidate engine blobs. Rotate A/B/A
execution through all positions with identical fixture bytes and
three interleaved rotations. Measure both actual loopback HTTP and
the same signed handler in-process. Separate steady requests from
a representation-cache-purged arm (not cold storage), and direct
target status, authority route and original bytes as clean gates.
No benchmarking patch modifies the tested engine. Local replay
numbers and signed request results stay separate.

Before timing, also record each signed range's exact intersection with
STORED payload, DEFLATE payload and raw metadata using the Go ZIP reader.
Require geometry to agree in every executable/run. A STORED optimization
cannot explain a range consisting exclusively of metadata and DEFLATE.
