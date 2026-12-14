# MA3148 · Three.js optimizer pressure: treatment not exercised

Eight SHA-512-pinned official npm releases yielded 36 file versions (37,064,521 selected bytes). No package code ran. Three fresh cold optimizer processes (stock, compact descriptor candidate, stock control) ran against the same 384 MiB Go memory target, with plan caching disabled. All applied 31 changes, wrote 481,114 bytes, and matched the reopened content/proof digest.

All three recorded **zero** eligible raw or compact locality descriptors. The compact arm allocated 4.0915 GB versus 4.0944 GB stock and 4.0942 GB stock control. Neither the measured allocations, the sampled live Go heap nor timing measure a treatment effect here. The memory target is not an RSS cap.

Do not infer that compact descriptors failed on an exercised workload, or that the DF96 mixed fixture was reproduced. Before retesting under pressure, establish coverage of eligible nonempty programs using a threshold trace. See [recipe](PLAN.md), [acquisition proof](raw/acquisition-proof.json) and [measurements](raw/measurements.txt).
