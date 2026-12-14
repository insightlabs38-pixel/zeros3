# MA3230: Materialize detached roster timestamps once

The handler always renders initiation in the same ISO format.
Compare a 16-byte detached row and a shared canonical timestamp arena
to MA3224's 40-byte time.Time row. A normal 24-byte ISO timestamp
should cost the same logical retained bytes and save repeating time
conversion and small allocations on every warm page. Measure the
conversion cost, actual charge, exact template bytes and isolated
warm pages. No production wiring or cache policy change.
