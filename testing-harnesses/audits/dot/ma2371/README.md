# MA2371: integrated placement pass after manifest retirement

Use the exact clean MA2367 engine and run actual `maintainOnline` passes under a local explicit policy that keeps the live chunk cold. First pass must hold an inline-metadata pack; after ordinary deletion and retention, the next pass must automatically offload that same still-live pack, verify all uploaded bytes and preserve the survivor. The next idle pass must not repeat offload. This adds actual integration to the MA2367 isolated scheduler/usage and snapshot controls. Staged; not an engine patch.
