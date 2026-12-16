# MA4322: use URL-key expansion samples as a gate, not a budget
MA4316 shows that large percent-heavy keys cause output-buffer
growth. Proportional sizing overestimates if only sampled keys
are escaped. Factor the measured policy against a full exact
count on positive samples, preserving signer, percent bytes, page
boundary and control shapes. Include the reverse: most keys are
escaped but none of the first-stage sample. Keep the old behavior
when the sample is negative. Do not turn favorable CPU on one
response width into a general default.
