# MA3139 · Same-union forecast reuse: kernel finding only

The placement estimator depends on nonzero membership and metadata,
not the multiplicity of shared component references. In normal and
race, a 640-point dense oracle matched every stock estimate with
347 full scans instead of 640. The sparse zero-crossing control
matched all 640 and still required all 640 scans. No timing claim.

The initial native harness generated real options but failed to call
the solver's partition step. Its reported placement size was zero
and it performed one forecast per arm. Those native checks did not
exercise a meaningful joint-placement workload. Retained for
reproducibility, not as positive performance evidence.

MA3149 explicitly builds and verifies the real ordered partition
before solving. Do not change forecast invalidation on the strength
of the kernel alone.
