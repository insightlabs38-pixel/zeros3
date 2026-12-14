# MA3118 · Expand the archived point codec parity gate

The clean MA3116 source matched the full decoder in 1,280 generated
point controls and refused 640 incomplete or extra suffixes in each
normal and race phase. This extends validation to raw and canonical
manifest IDs, shared and separate version IDs, raw ETags, offset
timestamps, and unusual sequence order. All controls are internal
serialized rows. No engine change, format flag or network stress.
