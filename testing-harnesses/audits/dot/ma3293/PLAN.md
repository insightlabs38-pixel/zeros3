# MA3293: One exact flat-and-single-piece proof stamp

Combine the qualified MA3276 caller change with MA3291's
single-piece proof path under one producer identity. Generate both
from the exact DF97/98 owner; don't stack two stamps. The fast
path must resolve the current authority record through the same
resolver, check declared and loaded full-body length and compute
the same SHA-256. Other bodies keep ordinary byte checks and
the original graph decisions.

Gate on MA3291's actual stored-pin and delta results, malformed
and missing record diagnostics, older authority controls, normal
and race, both Linux builds and exact forward/inverse. No release
branch changes or new storage format.
