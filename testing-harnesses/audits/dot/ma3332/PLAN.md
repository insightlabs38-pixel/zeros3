# MA3332: Scale the real streaming-plan holdout

Keep the exact MA3327 engine and widen the native checkpoint
from 384 to 3,072 keys, with 192 post-checkpoint overwrites.
The dense test now covers the full populated prefix, not a
fixed-width subprefix. Compare ordered version IDs, metadata,
age cutoff, point/missing controls, and repeat-stock timing.

This is a separate ordinary scale holdout; the byte-identical
MA3327 engine already passed native race including a write
after capture. No default change, and no replacement for the
whole-command benchmark (MA3329).
