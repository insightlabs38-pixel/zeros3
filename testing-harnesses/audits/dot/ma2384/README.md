# MA2384: clean pipelined-edge prefetch on the integrated bundle

The direct signed MA2374 and abandonment MA2378 results agree: two instead of three backend requests on the Zstandard-source fixture, fixed payload bytes; nginx ties. Carry an explicit true/false "whole records" argument from the reader type to the existing prefetch planner. Pipelined range data already reads complete chunks then slices the response; serial reads keep partial-read planning unchanged. Depends on the MA2377 integrated bundle. The clean test detects actual pipeline selection and checks complete/partial client return. Require exact reapplication, producer stamps, focused/race checks and both Linux builds. Pending.

## Qualification

Patched engine `824286da6acfda83c946645215f5e6a2c6b4b66a`, regenerated against integrated DF84/85. The clean code passed seven focused and three race tests, including start detection and exact full/early/late bytes on both native fixtures, plus producer stamps, exact patch replay and Linux amd64/arm64 builds. No full suite or ARM execution. This optional artifact includes MA2377; the GET result comes from the separate MA2374/MA2378 controlled pilots. Apply only to the pinned DF84/85 source.
