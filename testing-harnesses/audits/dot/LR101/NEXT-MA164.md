# MA164 next: harden and qualify multipart page selection

Start from MA163 plus the exact LR101 preview as a control. Select the
dense/sparse threshold and probe budget with replayed held-out maps and
real signed ListParts XML, near-boundary markers, replacements, and mixed
work. Also test a narrow, exact ListMultipartUploads prefilter for
maxUploads==0, past-cursor and delimiter-aware cases, or record why it loses.
No format change, no dependencies, and no weaker snapshot guarantees.
