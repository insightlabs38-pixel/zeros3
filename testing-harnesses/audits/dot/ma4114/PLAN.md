# MA4114: qualify bounded kind-8 encoder scratch reuse

MA4086 measured raw-input and output-plane reuse independently.
Take both, from pristine DF110/111, if ordinary/race exact proof
and paired direct allocation results hold. Keep independent scratch for
each reader and retain at most one input and one output window.
A successful source read fills the raw window before hashing/XOR,
and a plane buffer is only reused after it is fully consumed.

Verify a real stored model root with an actual two-hop tensor and
XOR-plane body, prior base retirement and native GC/repack, exact
signed whole/ranges, owner model lifecycle, normal/race, one producer
stamp, both Linux builds, and byte-exact patch inverse. Keep
unrelated model range and serialized window-width experiments separate.
