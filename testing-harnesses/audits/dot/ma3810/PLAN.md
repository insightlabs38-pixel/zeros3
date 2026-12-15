# MA3810: clean selective CAR/flat-TAR base routing
Port only the qualified MA3784 idea to the untouched DF108/109 owner.
A CAR uses the current bounded range dispatcher; a Concat uses its
native range reader only when every touched member is stored, without
enabling the optional tree path. Others fall back as before. Check
signed proven descendants, exact forward/inverse hunks, whole-base
reads and read-at EOF semantics, both architectures, and adjacent
authority/producer regression gates. Keep the experimental price separate
from this patch; no planner/admission changes and no new formats.
