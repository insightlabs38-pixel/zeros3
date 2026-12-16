# MA4174: normalized CLR matches abundant, whole-program gains not established

Three pinned adjacent public NuGet assembly pairs. Both ordinary and race
rebuild the **exact full DLL** with the native framed delta decoder, no
execution. All twelve candidate byte counts and program SHA-256s agree.

| Pair | Generic bytes | Generic cut at all methods | Raw method | Normalized method |
|---|---:|---:|---:|---:|
| Microsoft.CodeAnalysis.Common | 1,480,052 | 1,524,010 | 1,523,977 | 1,528,569 |
| Newtonsoft.Json | 20,197 | 24,737 | 24,752 | 24,470 |
| System.Text.Json | 40,336 | 43,516 | 43,455 | 43,358 |

Normalized matches exist for 17,079/17,237 CodeAnalysis, 4,060/4,064
Newtonsoft and 4,121/4,124 STJ methods, but the cheap local selector chooses
only 3,414/384/417. Two normalized arms slightly improve the boundary-cut
control, none beats the actual generic delta. Base pinning after expiry
is much more expensive than an independent target, even when a base
already retained is helpful. These are native encoded program bytes
and independent base prices, not whole store space or read time.

Hold the matcher. [MA4186](../ma4186/PLAN.md) removes artificial clipping of
unmatched ranges and tests exact COPY/ADD coalescing independently before
rejecting the entire direction.
