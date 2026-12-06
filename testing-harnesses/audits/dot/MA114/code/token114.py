from pathlib import Path
import sys
base,dest,refs=map(Path,sys.argv[1:])
s=base.read_text()
i=s.index('func repCLRowOf(')
j=s.index('// Port source:',s.index('func repCLValOf(',i))
old=s[i:j]
new=old.replace('''	for _, x := range repCLSetTables(set) {
		if x == t {
			return t, r, true
		}
	}''','''	if repCLTokenTable(set, t) {
		return t, r, true
	}''').replace('''	for _, x := range repCLSetTables(set) {
		if x == table {
			if row > 0xffffff {
				return 0, false
			}
			return uint32(table)<<24 | row, true
		}
	}''','''	if row <= 0xffffff && repCLTokenTable(set, table) {
		return uint32(table)<<24 | row, true
	}''')
assert new!=old and 'repCLSetTables(set)' not in new
helper='''// Token reference membership is a fixed set of CLI table identifiers. Keep
// ordinary, coded, embedded and null rows in their own unchanged branches.
func repCLTokenTable(set uint8, table int) bool {
	const types uint64 = 1<<repCLTTypeDef | 1<<repCLTTypeRef | 1<<repCLTTypeSpec
	const methods uint64 = 1<<repCLTMethodDef | 1<<repCLTMemberRef | 1<<repCLTMethodSpec
	const fields uint64 = 1<<repCLTField | 1<<repCLTMemberRef
	const sig uint64 = 1<<repCLTStandAloneSig
	var mask uint64
	switch set {
	case repCLSetTokMethod:
		mask = methods
	case repCLSetTokField:
		mask = fields
	case repCLSetTokType:
		mask = types
	case repCLSetTokSig:
		mask = sig
	case repCLSetTokAny:
		mask = types | methods | fields
	default:
		return false
	}
	return uint(table) < 64 && mask&(uint64(1)<<uint(table)) != 0
}

'''
dest.write_text(s[:i]+new+helper+s[j:])
refs.write_text('package main\n\n'+old.replace('func repCLRowOf(', 'func row114Reference(',1).replace('func repCLValOf(', 'func val114Reference(',1))
