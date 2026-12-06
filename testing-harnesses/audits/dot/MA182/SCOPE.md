# MA182: recycle the acquired ingest buffers after workers join
Make resource return explicit and independent of availability queue state. Preserve worker topology, cancellation, errors, and durable publication. Compare actual first/late read errors, sink failures, panic, successful exact hash, and native signed ingest regression under normal and race runs.
