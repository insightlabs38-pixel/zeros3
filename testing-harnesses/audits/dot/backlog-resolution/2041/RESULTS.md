# Qualified independent CLR component scratch; retained as held

Exact standalone candidate replay: Git blob 714f928ca135ae578140b785ba0d01d2884a274e, SHA-256 3452a2fbca4988e1ba01efc8f3fd949ffdefeb41916ebed50342d725cd67f9b3. Native build, full normal panel, producer identity, focused race, and zero-fuzz replay all succeeded. All six official CLR DLL fixtures retained exact stock component and metadata identities, complete decoded bodies, caller buffer reuse and failure/trace comparisons. Normal medians (stock → candidate):

| Source | CPU ms | Allocated bytes | Allocation calls |
|---|---:|---:|---:|
| Newtonsoft.Json 13.0.1 | 115.310 → 114.161 | 26,275,320 → 26,136,024 | 118,923 → 117,835 |
| Newtonsoft.Json 13.0.2 | 103.417 → 103.761 | 26,426,208 → 26,288,992 | 119,750 → 118,678 |
| Newtonsoft.Json 13.0.3 | 118.626 → 118.289 | 26,426,480 → 26,289,264 | 119,752 → 118,680 |
| System.Text.Json 9.0.0 | 97.580 → 97.946 | 25,879,320 → 25,777,416 | 110,639 → 109,843 |
| System.Text.Json 9.0.1 | 108.141 → 109.822 | 25,879,240 → 25,776,824 | 110,615 → 109,815 |
| System.Text.Json 9.0.2 | 127.132 → 105.720 | 25,878,728 → 25,776,824 | 110,611 → 109,815 |

The modest repeatable allocation reduction is real, but roughly 0.4–0.53% of whole decode bytes and below 1% of call count. Five of six CPU medians are near parity; the sixth is not evidence of a universal improvement. This candidate duplicates a full header validation routine. Hold the independent candidate rather than adding duplicate validation logic for this small benefit; a shared parser implementation with the same generic and caller-owned contracts may make it worth revisiting. No engine default change or cumulative integration.
