"""Build only the initial locator grouping candidate on pristine DF38."""
import argparse,pathlib
p=argparse.ArgumentParser()
p.add_argument('src',type=pathlib.Path)
p.add_argument('dst',type=pathlib.Path)
p.add_argument('lane',choices=['adaptive','fixed'])
a=p.parse_args()
s=a.src.read_text()
anchor='// build derives runs for files from their pack indexes in batches of about'
pos=s.index(anchor)
tail=s.index('\n// writeRun writes one run',pos)
old=s[pos:tail]
lane='''	for target := steady; ; {
		next := min(2*target, maxRows)
		if next == target || locBuildBirths(files, next, locRunFanIn-1) < locRunFanIn {
			return next
		}
		target = next
	}
''' if a.lane=='adaptive' else '	return maxRows\n'
helper='''// Initial construction must bound working memory, but using the steady
// residency limit as its sort group can birth dozens of short-lived runs.
// Keep the same indivisible source-pack grouping and do not change spill
// admission, existing sidecars, or default behavior above this floor.
func locInitialBuildTarget(files []packInventoryFile, steady int) int {
	const maxRows = 32 << 10
	if steady <= 0 || steady >= maxRows || locBuildBirths(files, steady, locRunMaxRuns) <= locRunMaxRuns {
		return steady
	}
'''+lane+'''}

func locBuildBirths(files []packInventoryFile, limit, stop int) int {
	n := 0
	for start := 0; start < len(files); {
		end, _ := locBuildGroup(files, start, limit)
		n++
		if n > stop {
			break
		}
		start = end
	}
	return n
}

func locBuildGroup(files []packInventoryFile, start, limit int) (end, n int) {
	end, n = start+1, files[start].hint
	for end < len(files) && n <= limit && files[end].hint <= limit-n {
		n += files[end].hint
		end++
	}
	return end, n
}

'''
new=old.replace('locResidentRecords records, and appends them to the manifest (caller holds','the build target records, and appends them to the manifest (caller holds')
new=new.replace('var made []string','''limit := locResidentRecords
	if len(m.Runs) == 0 {
		limit = locInitialBuildTarget(files, limit)
	}
	var made []string''')
loop='''		end, n := start, 0
		for end < len(files) && (end == start || n+files[end].hint <= locResidentRecords) {
			n += files[end].hint
			end++
		}
'''
assert new.count(loop)==1
new=new.replace(loop,'		end, n := locBuildGroup(files, start, limit)\n')
a.dst.write_text(s[:pos]+helper+new+s[tail:])
