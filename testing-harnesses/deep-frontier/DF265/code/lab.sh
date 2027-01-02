#!/bin/sh
# lab.sh LAB STORE FROM QUERIES [LIMIT]: each query of a file (name, tab, SQL) by joins of two (force 1), as the plan chooses (0) and again (10: A/A), in turns in one process, medians of 3 to 5.
# LAB: go test -tags df265lab -c. FROM: names of the query, as "g=ID". What joins of two do not finish in LIMIT seconds (40) is told so, and the other two go on alone.
lab=$1 store=$2 from=$3 limit=${5:-40}
run() { MW_STORE=$store MW_FROM="$from" MW_QUERIES=$q MW_FORCE="$1" MW_N=$2 timeout $3 $lab -test.run 'TestDF265Lab$' 2>&1 | grep force; }
q=$(mktemp)
while IFS= read -r line; do
	printf '%s\n' "$line" > $q
	a=$(run 1 1 $limit)
	if [ -z "$a" ]; then
		echo "$(printf '%s' "$line" | cut -f1): joins of two > $limit s"
		run "0 10" 5 120
	else
		ms=$(echo "$a" | sed 's/.* ms *\([0-9]*\).*/\1/')
		n=5; [ "$ms" -gt 3000 ] && n=3
		run "1 0 10" $n 300
	fi
done < "$4"
rm -f $q
