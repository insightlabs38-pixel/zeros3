# 1212 — compound direct remote capture restore through current native stage

Independent test-only provider reference, building on1209/1210/1211. Existing signed capture record, exact captured tree root with held generation, selected member typed roots/snapshot descriptors, known manifest identities and independently verified actual chunk reads populate an ordinary private read-only bundleView. Existing native CaptureAt and CaptureRestore do all record, member, root/body checks and staged restoration without any source mutation or new endpoint. Actual compound volume/tree/snapshot source, whole, selected tree+snapshot and volume-only, compare every restored regular-file SHA with existing native local CaptureRestore; normalize only intentionally generated snapshot catalog exported timestamp. Bounded 4 MiB chunk cache, actual 0/8ms local delay body traffic. This is a prototype/reference only, not a production remote capture mode or resume/failure qualification.


Exact original historical artifact sha256: 356a4f879cf101e4265faf3eee4679857aa2ba6b8599e37177518b70a65c7f1f. Independent study or checkpoint; not a cumulative patch.
