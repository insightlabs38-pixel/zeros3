# Resume the planner profiler with a regular compiler input

Go declined to embed zeros3.go when the profiler build
materialized it as a symbolic link. Copy the untouched, pinned
engine as a regular file and verify its exact blob before build.
Apply the same setup correction before the managed profile's
first run. No test or profile ran in the failed planner build;
this retry does not replay any completed cases.
