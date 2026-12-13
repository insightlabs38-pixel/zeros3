# MA2527: seal the unchanged-wire preview add-on

MA2524 already checked the native combination. Regenerate only the
official source-map and producer metadata, then verify the compiled
producer stamp and Linux amd64/arm64 builds separately. The resulting
unified patch applies over the sealed MA2510 engine, byte for byte.
Destination projection and experimental window/stream patches are
not included. The intermediate owner integration remains read-only.

Result: exact sealed engine blob `a59582f6b3b7ef0dcf1209542c705f9ea1554913`. Compiled producer identity and both Linux builds passed, and applying the add-on to MA2510 recreated every sealed source byte.
