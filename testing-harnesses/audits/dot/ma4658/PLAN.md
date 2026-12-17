# MA4658: ordered membership for interrupted restore staging cleanup

The current interrupted-restore cleanup keeps a hash map of every
inventory path. Compare an owned path slice in the same component
order as the filesystem walk and a single advancing cursor. Both
arms own exactly the path bytes. Compare actual walk decisions across
thousands of real scratch paths, omitted desired files, odd extra
filenames, an undeclared parent, and a checkpoint exception. Record
only the removal/SkipDir plan; do not delete anything in this probe.
Keep the authenticated input and original comparator unchanged.

An independent hosted walk model compares the full ordered skip plan
for all 8,192 presence sets in a 13-name small tree, with extra files
and nonexistent desired paths. Run `node abstract-model.js`; this is
not native filesystem or crash-recovery evidence.
