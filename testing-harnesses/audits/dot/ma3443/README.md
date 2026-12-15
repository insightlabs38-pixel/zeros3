# MA3443: sealed bounded streaming for large redo quarantine
Standalone DF104/105 `b82b981af56f90bbc8201e3eb055948b738b2ffa`.
For large old tails, a bounded copy replaces the materialized byte
slice. The original byte cap, small-tail path, EOF-prefix behavior,
temp sync/rename, parent sync, and later journal write remain.
The sparse extent experiment is separate, not included here.

Six ordinary/five runtime race groups passed. An actual child process
died after the quarantine was published but before the live journal
write; its journal was still byte-exact to the pre-repair file and the
diagnostic copy had the same hash. Restart recovered the exact original
journal and object bytes, with the same old diagnostic bytes retained.
Failed reads do not publish partial output. Both Linux builds and
exact inverse passed. [MA3438](../ma3438/README.md) measures memory
and wall time in a separate controlled recovery fixture, not power loss.
