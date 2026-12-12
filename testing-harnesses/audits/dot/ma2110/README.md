# MA2110: reuse the exact pinned stamping launcher

When a candidate changes the producer-stamped single Go source file,
compiling a fresh *baseline* test launcher just to regenerate those
stamps took 51.6 seconds in this run. Reopening its verified cached
binary took 0.35 seconds. Each attempt stamped its own copy of the same
MA2105 candidate, with exact byte-for-byte equality to the previously
qualified source and to each other.

The 58 MiB artifact is local only. The helper keys it on the pinned
baseline source, all baseline test files, Go module, toolchain path
and version, target OS/architecture, cgo setting, and Go flags.
It verifies its digest before each reuse and builds under a lock.
It is scoped to the fixed native campaign environment, not a general
cross-host cache. The script and raw timing receipt are preserved.

Reuse removes only redundant updater builds. It does not reuse or skip
fresh candidate tests, race qualification, source identity comparison,
or cross-platform builds. MA2108 consumes this path under the same lock.
