# MA3198 · Avoid the negative file open for known packed entries

MA3197's actual shadow reproduced every graph and hit count, but its
fallback first opened a missing loose name and was slower on CMake
and libarchive. Test dispatching directly to a known immutable packed
entry, then falling back to the ordinary loose path on a route miss.
Use identical real graph workloads and add a duplicate loose arm
with every order of the three treatments. Packed and loose keys
remain disjoint in this experiment. Do not select a production
precedence rule or change existing cache state.
