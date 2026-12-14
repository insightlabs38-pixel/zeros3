# MA3223: Retained-body hazard in a multipart roster view

MA3216/MA3220's cache retains pointers to whole multipartUpload objects.
Even after abort/completion, an otherwise useful base can keep the old
object's part maps and chunk refs alive until a rebuild. Measure live
Go heap after exact bounded removals and independently price storing
only immutable key, upload ID and initiated time, which are sufficient
for XML. Separate structural reachability from sampled live heap, and
show the extra retained identity-array cost of a detached view. Do not
recommend the pointer prototype for production.
