# MA3728: retry the uncompiled MA3714 price without rerunning qualification

MA3714's first stock compilation stopped on an unused errors import.
MA3712 already qualified the candidate; do not rerun it. Preserve
the original failed attempt, refresh the benchmark input hash, and
run only the two stock/candidate benchmark executables and paired
fixture reads. Confirm stage completion only after MA3714's own
native digest and comparison gates pass.
