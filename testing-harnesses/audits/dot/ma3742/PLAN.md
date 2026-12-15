# MA3742: resume the uncompiled zero-cache clean guard

MA3726 prepared and attested source, but its focused test compared an
int64 page-read counter to uint64. Preserve that attempt and correct only
the assertion type. Reuse only native phases whose immutable input still
matches; never rerun the already-complete MA3716 pressure experiment.
