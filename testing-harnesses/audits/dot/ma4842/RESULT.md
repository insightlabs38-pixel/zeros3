# MA4842: independent verified-row replay over signed HTTP/2

Go 1.27's 12,017 regular source path names and 12 actual stored manifest
references, with a separate escaping perturbation and unchanged 128-row
control. Roster SHA-256: 52660ca2662b6c895c98fc21ffd3fbab947b3323b879f57a1dc1beaf36cf5e4d.
Each successful response matched independent typed Go JSON bytes. Normal
and race gates passed, with exact expected 2xx status, HTTP/2, known/unknown
wide Content-Length, and concurrent requests on the same reusable transport.

| Wide corpus / concurrent requests | Ordinary allocation MB A / reuse / B | Process CPU ms A / reuse / B | Wall ms A / reuse / B |
|---|---:|---:|---:|
| Source / 1 | 23.90 / 19.88 / 23.83 | 44.02 / 30.32 / 44.85 | 34.48 / 22.73 / 35.28 |
| Source / 4 | 97.24 / 82.49 / 97.87 | 173.18 / 120.59 / 156.31 | 87.99 / 61.47 / 80.54 |
| Escaped / 1 | 24.53 / 22.24 / 24.56 | 48.57 / 33.42 / 47.87 | 37.03 / 23.93 / 39.26 |
| Escaped / 4 | 101.60 / 84.69 / 100.89 | 175.46 / 133.76 / 163.38 | 89.37 / 67.94 / 82.56 |

CPU and wall beat *both* controls in the same 11/12 wide ordinary and
12/12 wide race comparisons. Ordinary median process CPU saved 18–31%
versus the lower of the control medians. Race wide allocation/elapsed/CPU
also improved; see raw logs. Small stock-route timing moved with noise.
CPU combines server, client and runtime; these are local signed fixture
results, not an external p95 or CPU claim for portable verification alone.
Proceed to standalone one-stamp qualification in MA4848, not a default
rollout. Bounded writer alone and the composed replay cannot be stacked.
