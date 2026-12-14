# MA3093 · Completed queue slots and reachability

In 27 controlled Go cases, advancing the slice retained heap objects
referenced by the hidden, completed prefix. Clearing that prefix kept
the same live suffix and let Go collect its former payloads. The
largest modeled case released 255 × 64 KiB (15.94 MiB). This proves
reachability, not production RSS or how long a live queue holds it.
A native queue lifetime gate is still required before changing it.
