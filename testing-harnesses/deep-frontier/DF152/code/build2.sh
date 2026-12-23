# build2.sh ARM SRC: lab binary from another engine source
t=$S/t/$1; rm -rf $t; mkdir -p $t; cp /home/user/zeros3/go.mod $t; cp $2 $t/zeros3.go; cp $S/lab/*_test.go $t; cd $t; CGO_ENABLED=0 go test -c -tags df152lab -o $S/bin/$1.test .
