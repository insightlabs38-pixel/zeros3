# MA4870: exact behavior, no active streaming measurement
The actual 512 MiB logical object's signed HTTP/2 descriptor and closure
control matched in ordinary and race. However, inspection found that
the new route never reached its intended compact streaming writer.
A nonnil empty placeholder encoded `"chunks":[]`, while the writer
requires the internal `"chunks":null` sentinel before it will start
the verified array. It therefore fell back to the buffered writer.
All measured allocation and timing variations are mixed fallback
behavior, **not** evidence for or against active compact streaming.
[MA4876](../ma4876/PLAN.md) fixes the internal placeholder and asserts
fast-path activation per wide request, plus no activation on closures.
