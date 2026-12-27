# DF219 state

- Status: DF216_COMPLETE DF217_COMPLETE DF218_COMPLETE DF219_COMPLETE DF216_DF217_DF218_DF219_INTEGRATED. Published to research/next by fast-forward.
- Qualification: authority clean (1410 s); fast failed on one test, TestDF159Groups, unchanged since the pin and not reproduced in 206 focused runs (raw/gate.txt). Not a clean fast gate.
- Owner token: df219-9a0df1801a01. Lease RELEASED at publication; renewal stopped.
- Baseline pin: research/next 3d9d7c5f30e5a73841e6654bff88e65ea6563f64 (DF212_COMPLETE DF213_COMPLETE DF214_COMPLETE DF215_COMPLETE
  DF212_DF213_DF214_DF215_INTEGRATED, all leases released), engine blob 57fb5ab3bb14a7bbd6c84ac480afda30296e8156.
- Predecessor slot DF215: COMPLETE, released, published at the pin. No recovery needed.
- Integrated, each READY on the pin with its lease released, by merge: DF216 7fa4fd64, DF217 6e31ed20, DF218 6dfb9c41.
- Source: f096e86d57896c4b8500f7245541d24ef4c9fa34, engine blob 333791bdbdf441b62a4ef7146493b00e2ccec4fe; the commits after it hold only STATE and the report.
- Taken by this group: sections 16zi2, 16zz3, 16zj5, 16zj6; routes groups of `/_zeros3/v1/checkpoint`, `/_zeros3/v1/array/`, `/_zeros3/v1/corpus`; discovery `checkpoint_groups` 1, `arrays` 1, `corpus` 1,
  `capture` 4; commands `checkpoint group|fetch`, `array`, `corpus`, `experiment`. No store feature, root version or journal record.
- 306 of the 3228 tests that fast selects have no recorded cost (9.5% of 10%). `go generate .` twice after new source-map rows; producer source after any change of zeros3.go.
- Supplementary items: DF219's done; DF218's two done as DF218 reports (publication still lists both versions in full). No successor is started.
