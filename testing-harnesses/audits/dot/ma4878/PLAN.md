# MA4878: independent medium/large compact-descriptor holdout

After MA4876 proves actual branch activation, change the streamed input
block and logical object sizes, with escaped descriptor header metadata.
Use medium and larger physical manifests (192 and 768 MiB logical),
signed HTTP/2, one and four concurrent requests, and three rotating
duplicate buffered known-length controls. Compare against the known
typed response, preserve exact byte count and body, and enforce real
streaming activation at the response count under concurrency. Check
early close and valid follow-up. Timing, process CPU, and allocation
separate; do not extrapolate to snapshots, retained versions or closure.
