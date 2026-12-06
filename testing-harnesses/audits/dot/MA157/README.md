# MA157: share already verified cold dictionary work

Concurrent misses for the same path and digest used to decode the
same native dictionary independently. Share successful work only when
the immutable pack snapshot also matches. Keep the existing positive
cache, FIFO, digest check and dictionary-copy logic. On failure, the
waiters make independent reads and no failure is cached. Keep at most
64 in-flight records; under pressure, use the existing verified path.

| Cold operation | Baseline decodes | Selected | Other observed cost |
|---|---:|---:|---|
| Local burst, eight readers/four Go processors | 4 | 1 | 635→159 KB allocated |
| Loopback burst, 32 readers, index present | 2 | 1 | 0 GET both |
| Loopback burst, 32 readers, no index | 32 | 1 | 1 GET both; 25.10→7.93 ms |

Remote setup artificially adds 6 ms to ranged GETs. The page cache
already merged the wire request, so the main win is avoiding duplicate
dictionary decoding and allocation. No blanket warm or WAN speed
claim. Local elapsed gains were mixed at two processors.

An independent read-lock experiment improved warm concurrent lookup
but slowed solo hits on both processor counts. Kept as an alternative,
not combined in the preferred patch. Same digest at different pack
paths stayed isolated; transient unavailability did not leave a
cached failure.
