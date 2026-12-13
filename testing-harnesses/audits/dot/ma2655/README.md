# MA2655: cheap conservative preflight without retaining an envelope

The current native planner renders the commit request to
check its size and then renders again to send it. Reusing
the first render retained too much for its signed benefit
in MA2639. Model a safe upper bound on already validated
canonical descriptors instead; when the bound fits the
cap, the first render is unnecessary. Near the limit,
run the exact existing encoder and keep the real limit
check at send. The bound is not a replacement for either
validation or the receiver's cap.

Test arbitrary JSON strings, optional fields and media,
and compare canonical captured CMake descriptors at six
window sizes. This is an allocation/timing model; it
does not bypass preflight in the native planner yet.

None of 640 randomized envelopes understated the actual
encoding; all 90 timing/shape arms matched their declared
bounds. The 250-entry CMake window was 15.43 MB real and
16.26 MB bounded, so the bound could certify it under
16 MiB. For 271 entries, actual 16.73 MB still fit but
the 17.63 MB bound could not certify it; exact sizing
remains needed. The model bound allocated nothing at the
median, excluding actual rendering at send.
