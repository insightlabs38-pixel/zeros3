# MA546: check the dense dictionary CPU result under calibrated affinity controls

Compare exact existing stock MA524, compact MA540, and field-only MA545 binaries with identical stock aliases, under the two CPU masks independently validated by [LR271](../LR271/RESULT.md). Do not change global scheduler settings. Four repeats × three spans on the same real 256-column Snappy dictionary, copy fixtures and exact recipe checks. Two mirrored variant comparisons inside each logical affinity and reversed order across both. Evaluate relative-to-alias timing, raw CPU and allocation together. Avoid interpreting one CPU ID's outlier as a platform-wide regression.

Future strong case requires no repeated adverse dense control at both pins and representation parity. If cleanup is needed, retain the four already-pinned comparator executables until this experiment finishes.
