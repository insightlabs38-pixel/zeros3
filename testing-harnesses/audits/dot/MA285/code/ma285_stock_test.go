package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func backupPathOK285Old(p string) bool {
	if p == "" || len(p) > 4096 || p[0] == '/' {
		return false
	}
	for _, c := range strings.Split(p, "/") {
		if c == "" || c == "." || c == ".." {
			return false
		}
	}
	for i := 0; i < len(p); i++ {
		if p[i] <= ' ' || p[i] > '~' || p[i] == '\\' {
			return false
		}
	}
	return true
}

func readBackupInventory285Old(name string, fn func(backupInventoryLine) error) ([32]byte, int64, error) {
	var zero [32]byte
	f, err := os.Open(name)
	if err != nil {
		return zero, 0, err
	}
	defer f.Close()
	h := sha256.New()
	br := bufio.NewReaderSize(io.TeeReader(f, h), 64<<10)
	head, err := br.ReadString('\n')
	if err != nil || head != backupInventoryHeader {
		return zero, 0, errors.New("backup inventory: bad header")
	}
	prev := ""
	for n := 0; ; n++ {
		line, err := br.ReadSlice('\n')
		if err == io.EOF && len(line) == 0 {
			break
		}
		if err != nil {
			return zero, 0, fmt.Errorf("backup inventory: line %d: %v", n+2, err)
		}
		s := string(line[:len(line)-1])
		a, rest, ok1 := strings.Cut(s, " ")
		sz, p, ok2 := strings.Cut(rest, " ")
		var l backupInventoryLine
		size, perr := strconv.ParseInt(sz, 10, 64)
		l.dir = a == "dir"
		if !ok1 || !ok2 || !l.dir && !isLowerHex(a, 64) || l.dir && sz != "0" || perr != nil || size < 0 || sz != strconv.FormatInt(size, 10) || !backupPathOK285Old(p) {
			return zero, 0, fmt.Errorf("backup inventory: line %d is malformed", n+2)
		}
		if prev != "" && backupPathCompare(prev, p) >= 0 {
			return zero, 0, fmt.Errorf("backup inventory: line %d is out of order or repeated", n+2)
		}
		if !l.dir {
			hex.Decode(l.sum[:], []byte(a))
		}
		l.size, l.path, prev = size, p, p
		if err := fn(l); err != nil {
			return zero, 0, err
		}
	}
	fi, err := f.Stat()
	if err != nil {
		return zero, 0, err
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, fi.Size(), nil
}

func readBackupInventory285PathOnly(name string, fn func(backupInventoryLine) error) ([32]byte, int64, error) {
	var zero [32]byte
	f, err := os.Open(name)
	if err != nil {
		return zero, 0, err
	}
	defer f.Close()
	h := sha256.New()
	br := bufio.NewReaderSize(io.TeeReader(f, h), 64<<10)
	head, err := br.ReadString('\n')
	if err != nil || head != backupInventoryHeader {
		return zero, 0, errors.New("backup inventory: bad header")
	}
	prev := ""
	for n := 0; ; n++ {
		line, err := br.ReadSlice('\n')
		if err == io.EOF && len(line) == 0 {
			break
		}
		if err != nil {
			return zero, 0, fmt.Errorf("backup inventory: line %d: %v", n+2, err)
		}
		s := string(line[:len(line)-1])
		a, rest, ok1 := strings.Cut(s, " ")
		sz, p, ok2 := strings.Cut(rest, " ")
		var l backupInventoryLine
		size, perr := strconv.ParseInt(sz, 10, 64)
		l.dir = a == "dir"
		if !ok1 || !ok2 || !l.dir && !isLowerHex(a, 64) || l.dir && sz != "0" || perr != nil || size < 0 || sz != strconv.FormatInt(size, 10) || !backupPathOK(p) {
			return zero, 0, fmt.Errorf("backup inventory: line %d is malformed", n+2)
		}
		if prev != "" && backupPathCompare(prev, p) >= 0 {
			return zero, 0, fmt.Errorf("backup inventory: line %d is out of order or repeated", n+2)
		}
		if !l.dir {
			hex.Decode(l.sum[:], []byte(a))
		}
		l.size, l.path, prev = size, p, p
		if err := fn(l); err != nil {
			return zero, 0, err
		}
	}
	fi, err := f.Stat()
	if err != nil {
		return zero, 0, err
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, fi.Size(), nil
}

func readBackupInventory285DecimalOnly(name string, fn func(backupInventoryLine) error) ([32]byte, int64, error) {
	var zero [32]byte
	f, err := os.Open(name)
	if err != nil {
		return zero, 0, err
	}
	defer f.Close()
	h := sha256.New()
	br := bufio.NewReaderSize(io.TeeReader(f, h), 64<<10)
	head, err := br.ReadString('\n')
	if err != nil || head != backupInventoryHeader {
		return zero, 0, errors.New("backup inventory: bad header")
	}
	prev := ""
	for n := 0; ; n++ {
		line, err := br.ReadSlice('\n')
		if err == io.EOF && len(line) == 0 {
			break
		}
		if err != nil {
			return zero, 0, fmt.Errorf("backup inventory: line %d: %v", n+2, err)
		}
		s := string(line[:len(line)-1])
		a, rest, ok1 := strings.Cut(s, " ")
		sz, p, ok2 := strings.Cut(rest, " ")
		var l backupInventoryLine
		size, lenOK := readBackupLength285([]byte(sz))
		l.dir = a == "dir"
		if !ok1 || !ok2 || !l.dir && !isLowerHex(a, 64) || l.dir && sz != "0" || !lenOK || !backupPathOK285Old(p) {
			return zero, 0, fmt.Errorf("backup inventory: line %d is malformed", n+2)
		}
		if prev != "" && backupPathCompare(prev, p) >= 0 {
			return zero, 0, fmt.Errorf("backup inventory: line %d is out of order or repeated", n+2)
		}
		if !l.dir {
			hex.Decode(l.sum[:], []byte(a))
		}
		l.size, l.path, prev = size, p, p
		if err := fn(l); err != nil {
			return zero, 0, err
		}
	}
	fi, err := f.Stat()
	if err != nil {
		return zero, 0, err
	}
	var sum [32]byte
	copy(sum[:], h.Sum(nil))
	return sum, fi.Size(), nil
}
