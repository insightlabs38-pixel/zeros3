# MA3232: Avoid cold header slice growth without overallocating a sparse bucket

MA3227's split capture helped a large curl shape but temporarily
allocated far more than the original arena build. Test pre-sizing just
when the store has one bucket, still bounded by the copy budget and
still repeatably checking actual membership. Preserve the original
bounded path for multiple buckets, including a target with many
unrelated uploads. Measure total allocated bytes, lock hold and full
capture outside lock. Do not trade away the exact compact view.
