# Multi-slot dense original delete-vector holdout

Actual v2.0 checkpoint, 150,123 original rows, 131,072-row groups, vacuum disabled, two visible row groups: 47,501 committed delete rows and 102,622 visible rows. Original delete metadata traverses 18 and three slots, consuming 17,544 and 2,744 bytes; 74 changed vectors, 73 bitmap and one sparse-valid masks. Exact SQL-visible row IDs and no guessed metadata offsets. This is an input holdout for the native 4755 reader and its slot budget control.
