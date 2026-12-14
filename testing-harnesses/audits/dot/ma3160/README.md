# MA3160 · Qualified standalone lazy local repair staging

Healthy local repair retries still run the full independent pack proof but stage zero bytes instead of 2,182,016. A real repair stages exactly 2,182,016 in either path. An unrelated damaged record still makes the whole proof fail. The signed remote sidecar deliberately stays on the eager path: both arms stage 1,201,372 bytes, using 2 origin GETs and 2,400,608 wire bytes.

Nine focused and nine race test groups passed, including physical repair publication cuts and remote offload/recall. Linux amd64 and arm64 built. The [standalone patch](sealed-df9596-lazy-local-repair-stage.patch) reapplied without fuzz to owner engine blob `f116e8feb7e5f94ae39034b7d017d6f2b774aee7` and matches `38e34a8b08162e0b51743f9d2a8da1147f3b1376`. It does not include other repair or transport candidates. This is staging-write accounting, not an RSS, throughput, or remote traffic win. See the [byte proof](raw/byte-proof.txt).
