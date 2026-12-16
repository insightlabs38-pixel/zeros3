# MA4376: price single-node declaration lookup CPU by reuse

MA4372 reduced bytes with cold one-shot requests, but a replay
reader can reuse one call and match the old map's setup amortization.
Use the exact earlier source and range controls, with five rotated
timing pairs for newly allocated vs repeated calls and first vs
last node. Measure process CPU and allocation, with no broad
HTTP or peak-memory assumption. Hold release positioning until
repeated call behavior is known.
