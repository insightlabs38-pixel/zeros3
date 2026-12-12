# MA2371: integrated placement pass after manifest retirement

Use the exact clean MA2367 engine and run actual `maintainOnline` passes under a local explicit policy that keeps the live chunk cold. First pass must hold an inline-metadata pack; after ordinary deletion and retention, the next pass must automatically offload that same still-live pack, verify all uploaded bytes and preserve the survivor. The next idle pass must not repeat offload. This adds actual integration to the MA2367 isolated scheduler/usage and snapshot controls. Staged; not an engine patch.

## Result

The actual complete placement calls passed on clean MA2367. The first pass retained one cold pack for a live inline manifest. After deletion plus history retention, the next ordinary pass automatically offloaded that same pack and verified the returned byte count against its complete object. The live shared object restored exactly; the subsequent idle pass did not re-offload. The inspected local file changed from 53,248 to 8,192 allocated bytes. The fixture used explicit cold placement and disabled unrelated GC/repack choices. The code and default policy were not modified in this batch.
