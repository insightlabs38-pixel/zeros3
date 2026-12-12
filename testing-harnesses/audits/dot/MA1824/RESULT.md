# MA1824: qualified outside-copy preflight on packed-only raw offline stores

Standalone superset of MA1815, on DF79 commit `22ab85f50dd6e1d7c6a92a99bb0d6b90ff62caf1`, original engine blob `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. In the already exclusive raw/hot staging context, a single verified-empty loose-root check plus absence of any outside packed locator allows skipping an impossible lookup. Anything with a live outside packed locator still gets stock full header/digest verification. A nonempty or unreadable loose root always uses the old behavior. No online, compressed, remote or serving-path shortcut.

MA1820 pilot avoided 12,288 futile lookups and allocated 37.36 instead of 43.46 MB in that fixture. This clean patch's native test verified empty, real loose survivor, and real surviving outside packed-copy controls; the latter two copied 3,071 rather than 3,072 exact records and restored all signed bytes. Six focused tests, five race checks, both Linux architecture builds, and zero-fuzz application passed; source stamp only was regenerated.

Do not apply this and MA1815 as separate patches; this includes MA1815.
