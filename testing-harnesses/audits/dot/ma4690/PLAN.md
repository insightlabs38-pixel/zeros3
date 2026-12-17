# MA4690: balance the initial response cost in the Go retention model

MA4684 isolated actual retained heap, but its typed arm did not encode the
initial response during setup. Both arms now marshal every initial reply in
the same order, with the same expected length controls and GC boundaries;
only which result remains reachable after the send differs. No actual server
change. Report retained heap, total allocation including initial response,
and replay separately. Do not treat cached Go slice traversal as network time.
