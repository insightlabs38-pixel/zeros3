# Setup-only failure
Source generator's exact substring selection missed the original declaration, so reference.go was not generated. Build exited1 without workload. Preserve error and original producer/experiment; corrected generator in5605, further compile-only error corrected5606.
