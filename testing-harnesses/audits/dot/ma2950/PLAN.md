# MA2950 · Qualify compact completed authority state

MA2939 found three transient maps track the same successful keys;
MA2944 found that completed size/depth can also replace large
per-body heap summaries. Keep the original cycle path and merge
only successful state. Future size/depth lookups use the checked
summary without rereading the record. On exact MA2938 verify
aliased roots, delta dependency order, retention, exact physical
authority trees and full-vs-incremental graph parity. Signed
native/race and both Linux builds; no on-disk or serving changes.
