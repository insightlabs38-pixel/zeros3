# DF64 Git audit: exact reusable changes, measured operational limits
Baseline `3089901d308b78e293f0abfff2a24fd3626db12c`, pristine `zeros3.go` Git blob `ad9afa57e2e55ac025a9e11593dc69d628a9de5d`. Publication stayed on `audit/dot`.

| Scope | Artifact | Result |
|---|---|---|
| Native whole replay | [MA931 patch](MA931/RESULT.md), [MA926 measured](MA926/RESULT.md) | Direct checked entry length and borrow one owned verified stream; CPU 9–20% lower across five signed controls. |
| Git ingest parse/resolve | [MA939 patch](MA939/RESULT.md), [MA937 measured](MA937/RESULT.md) | Reuse checked flate state; 71–89% less transient parse+resolve allocation in three histories, CPU reduced independently. [MA940](MA940/RESULT.md) measured complete native construction: 17–44% CPU and 61–80% fewer allocated bytes on three release packs, with identical native representation IDs. |
| Table assembly | [MA928](MA928/RESULT.md) | Single owned table and bounded multi-table sizing: isolated wins only. No default. |
| Packed replay prefetch | [MA930](MA930/RESULT.md), [MA936 true loose controls](MA936/RESULT.md) | Many fewer traced local ReadAt calls, same stored bytes, higher allocation. Held. |
| Structural read windows | [MA934](MA934/RESULT.md), [MA938](MA938/RESULT.md) | Single window reread more bytes; two pages prevent that, but warm-file CPU not reliably improved. Keep below original budget meter. |
| Storage research | [Path grouping](LR-GIT-PATH/RESULT.md) and [exact header splitting](LR-GIT-HEADER/RESULT.md) | Recent Git path grouping saves under 0.81% modeled price; header split only pays for deliberate producer drift, not natural history. |

Each independent patch includes a producer stamp. Do not stack stamps; remove generated hunks and regenerate one stamp on the exact source. [MA943](MA943/RESULT.md) is the qualified reusable two-change stack, without optional hints or new format policy.
