# MA2162: Frame wide grouped publications in the final buffer

For an already grouped pin/delta record with at least 64 typed pieces, reserve the exact record and outer frame space once. Compute both existing CRCs over their existing byte ranges, check closure and required features in the original order, and keep the existing append lock, generation check and sync. Small records, native rep roots and legacy publication keep their existing route. No record or frame format changes.

[MA2156](../ma2156/) measured 10–15% lower allocation through real grouped publishing at 64–4,096 pieces with byte-identical journal files. CPU and durable wall time were mixed: no speed claim. MA2162's separate actual 64-piece pin and delta prove the original complete frames and exact reopened objects, within the standard release and signed/race checks.

Apply to pinned DF81 `4074ce8` for engine `6ae104404482a26b557cf115d961abd9cfc6e634`. It does not include deferred durability, alternate CRC arithmetic, or the separate typed closure check MA2158.

Ten focused cases and eight race cases passed, with 144 identical proof/layout rows, 54 exact signed responses, both Linux builds and fresh portable application.
