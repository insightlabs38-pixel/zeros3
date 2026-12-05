# MA85: exact model recipe and range replay

Active; closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b. Contiguous zeros3.go 122071–123105: model recipe v1 serializer/parser, expand and residual reconstruction, point ranges and named tensors, ONNX discovery, model layout, streamed plane transforms and model base/encoder logic.

1. Price complete model write and reconstruction work separately. Reuse original and plane scratch across encode windows, eliminate unused base scratch for non-XOR ops, and compare exact byte transpose/fused native XOR. Recheck short writers and ordinary fallback; no hash/length proof or work budget relaxation.
2. Measure model metadata parse/selection: decode and range paths need validated names but not materialized strings; synthetic large valid recipe and real multiple-generation models distinguish costs. Experiment with reusable procedure-level parser validation/offsets only if source ownership and resource accounting remain exact.
3. Test point ranges across tensor and chunk boundaries and across stored/derived bases and unaligned planes. Investigate direct destination writes and per-plane scratch ownership separately. Report native signed whole/range read behavior, candidate correctness, and complete on-disk recipe/storage equality.
4. Audit ONNX layouts and encoder representation selection before closing; any independently compelling improvement should be measured. Do not count sparse header/prefix data as full artifacts. Compare against the isolated LR50+MA84 composition where applicable.
