# MA4584: challenge digest batching with equal workers and clustered absence
MA4572's request counts were exact, but its paced demonstration was
serial. Run both methods with the same four workers, identical 1 ms
loopback shaping and alternating order, using low and high rates of
missing manifests and one oversized row. Validate all signed results
and each fallback. Keep the isolated protocol; no deployment claim.
