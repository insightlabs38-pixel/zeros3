# MA3112 · Qualify a conservative shared-history-prefix graph patch

MA3105 verified exact graph results and reduced allocation on large
shared prefixes. Keep only same backing-array identity at 16 or more
entries. Do not scan for equal entries in separately allocated arrays.
Keep the representation lane unchanged, including UUID hints, and
keep the original graph report count. Different rows and prune/control
paths still execute existing root accounting.

Test real retained histories and prune against fresh reachability
marks, and run representation, authority/transient, corruption,
concurrent graph and both Linux build gates on the actual clean patch.
No elapsed-time or global default claim from one timed mark.
