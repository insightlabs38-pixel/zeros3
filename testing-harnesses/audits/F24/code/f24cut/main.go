// f24cut: deterministic fault cuts at real syscall boundaries of an unmodified
// engine process (linux/amd64). It ptraces every thread of the child, counts
// matching syscalls in one global order (strace counts per thread, which is
// ambiguous for a Go process), and at the k-th match either
//
//	kill:  sends SIGKILL to the whole process while it is stopped at syscall
//	       entry, so syscall k never runs (a process crash, not power loss);
//	errno: skips syscall k and makes it return -ERRNO (injected, labelled).
//
// Every matching syscall is logged with its global ordinal, thread, name and
// path, so each run records the boundary it actually reached.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
)

var names = map[string]uint64{
	"read": 0, "write": 1, "open": 2, "close": 3, "pread64": 17, "pwrite64": 18, "writev": 20,
	"fsync": 74, "fdatasync": 75, "truncate": 76, "ftruncate": 77, "rename": 82, "mkdir": 83, "rmdir": 84,
	"link": 86, "unlink": 87, "openat": 257, "mkdirat": 258, "unlinkat": 263, "renameat": 264, "linkat": 265,
	"fallocate": 285, "renameat2": 316, "sync_file_range": 277, "copy_file_range": 326, "statfs": 137, "fstatfs": 138,
}

var errnos = map[string]int{"ENOSPC": 28, "EIO": 5, "EDQUOT": 122, "EMFILE": 24, "ENFILE": 23, "ENOMEM": 12, "EINTR": 4, "EROFS": 30}

func main() {
	runtime.LockOSThread()
	sysList := flag.String("sys", "fsync,fdatasync", "syscalls to match (comma separated)")
	pathSub := flag.String("path", "", "only syscalls whose path contains one of these substrings (| separated)")
	at := flag.Int("at", 0, "act at the k-th match (0: count only)")
	every := flag.Bool("every", false, "with -mode errno: fail every match from -at on (persistent failure)")
	mode := flag.String("mode", "kill", "kill or errno")
	errName := flag.String("errno", "EIO", "errno for -mode errno")
	logPath := flag.String("log", "", "log of matching syscalls (default stderr)")
	writesOnly := flag.Bool("writeopen", true, "openat matches only when it may create or write")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: f24cut [flags] -- cmd args...")
		os.Exit(2)
	}
	want := map[uint64]string{}
	for _, n := range strings.Split(*sysList, ",") {
		nr, ok := names[n]
		if !ok {
			fmt.Fprintln(os.Stderr, "unknown syscall", n)
			os.Exit(2)
		}
		want[nr] = n
	}
	var subs []string
	if *pathSub != "" {
		subs = strings.Split(*pathSub, "|")
	}
	errno := errnos[*errName]
	var lw *bufio.Writer
	if *logPath != "" {
		f, err := os.Create(*logPath)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		lw = bufio.NewWriter(f)
	} else {
		lw = bufio.NewWriter(os.Stderr)
	}
	defer lw.Flush()

	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Ptrace: true}
	if err := cmd.Start(); err != nil {
		panic(err)
	}
	pid := cmd.Process.Pid
	var ws syscall.WaitStatus
	if _, err := syscall.Wait4(pid, &ws, 0, nil); err != nil {
		panic(err)
	}
	const opts = syscall.PTRACE_O_TRACESYSGOOD | syscall.PTRACE_O_TRACECLONE | 0x100000 /* EXITKILL */
	if err := syscall.PtraceSetOptions(pid, opts); err != nil {
		panic(err)
	}
	fmt.Fprintf(lw, "# pid %d cmd %q at %d mode %s errno %s sys %s path %q\n", pid, strings.Join(args, " "), *at, *mode, *errName, *sysList, *pathSub)
	syscall.PtraceSyscall(pid, 0)
	inSys := map[int]bool{}
	fixErr := map[int]bool{}
	count := 0
	acted := false
	exitCode := 0
	for {
		wpid, err := syscall.Wait4(-1, &ws, 0x40000000 /* __WALL */, nil)
		if err != nil {
			if err == syscall.ECHILD {
				break
			}
			if err == syscall.EINTR {
				continue
			}
			panic(err)
		}
		if ws.Exited() || ws.Signaled() {
			delete(inSys, wpid)
			if wpid == pid {
				if ws.Exited() {
					exitCode = ws.ExitStatus()
					fmt.Fprintf(lw, "# exit %d after %d matches acted=%v\n", exitCode, count, acted)
				} else {
					exitCode = 128 + int(ws.Signal())
					fmt.Fprintf(lw, "# killed by %v after %d matches acted=%v\n", ws.Signal(), count, acted)
				}
			}
			continue
		}
		if !ws.Stopped() {
			continue
		}
		sig := ws.StopSignal()
		if sig == syscall.SIGTRAP|0x80 {
			entering := !inSys[wpid]
			inSys[wpid] = entering
			var regs syscall.PtraceRegs
			if err := syscall.PtraceGetRegs(wpid, &regs); err != nil {
				syscall.PtraceSyscall(wpid, 0)
				continue
			}
			if entering {
				name, ok := want[regs.Orig_rax]
				if ok {
					path := sysPath(wpid, regs)
					if name == "openat" && *writesOnly && regs.Rdx&(syscall.O_WRONLY|syscall.O_RDWR|syscall.O_CREAT|syscall.O_TRUNC) == 0 {
						ok = false
					}
					if ok && len(subs) > 0 {
						ok = false
						for _, s := range subs {
							if strings.Contains(path, s) {
								ok = true
							}
						}
					}
					if ok {
						count++
						act := *at > 0 && (count == *at || (*every && count >= *at))
						tag := ""
						if act {
							tag = " <== " + *mode
						}
						fmt.Fprintf(lw, "%d\t%d\t%s\t%s%s\n", count, wpid, name, path, tag)
						if act {
							acted = true
							lw.Flush()
							if *mode == "kill" {
								regs.Orig_rax = ^uint64(0) // belt and braces: never run syscall k
								syscall.PtraceSetRegs(wpid, &regs)
								syscall.Kill(pid, syscall.SIGKILL)
								syscall.PtraceSyscall(wpid, 0)
								continue
							}
							regs.Orig_rax = ^uint64(0) // skip the syscall
							syscall.PtraceSetRegs(wpid, &regs)
							fixErr[wpid] = true
						}
					}
				}
			} else if fixErr[wpid] {
				delete(fixErr, wpid)
				regs.Rax = uint64(-int64(errno))
				syscall.PtraceSetRegs(wpid, &regs)
			}
			syscall.PtraceSyscall(wpid, 0)
			continue
		}
		event := uint32(ws) >> 16
		if sig == syscall.SIGTRAP && event != 0 {
			syscall.PtraceSyscall(wpid, 0) // clone event: the new thread is auto-attached
			continue
		}
		if sig == syscall.SIGSTOP {
			// initial stop of a new thread (or a real SIGSTOP): suppress
			syscall.PtraceSyscall(wpid, 0)
			continue
		}
		syscall.PtraceSyscall(wpid, int(sig)) // signal-delivery stop: pass the signal on
	}
	lw.Flush()
	os.Exit(exitCode)
}

// sysPath names the file a syscall acts on: an fd's link, or a path argument.
func sysPath(tid int, r syscall.PtraceRegs) string {
	fdPath := func(fd uint64) string {
		p, err := os.Readlink("/proc/" + strconv.Itoa(tid) + "/fd/" + strconv.FormatUint(fd, 10))
		if err != nil {
			return "fd" + strconv.FormatUint(fd, 10)
		}
		return p
	}
	switch r.Orig_rax {
	case 1, 18, 20, 74, 75, 77, 285, 277, 17, 0, 3, 138:
		return fdPath(r.Rdi)
	case 257, 258, 263: // openat, mkdirat, unlinkat (dirfd, path)
		return str(tid, r.Rsi)
	case 264, 316, 265: // renameat(2), linkat (olddfd, old, newdfd, new)
		return str(tid, r.Rsi) + " -> " + str(tid, r.R10)
	case 2, 76, 82, 83, 84, 86, 87, 137:
		s := str(tid, r.Rdi)
		if r.Orig_rax == 82 || r.Orig_rax == 86 {
			s += " -> " + str(tid, r.Rsi)
		}
		return s
	case 326:
		return fdPath(r.Rdi) + " -> " + fdPath(r.Rdx)
	}
	return ""
}

func str(tid int, addr uint64) string {
	var out []byte
	buf := make([]byte, 8)
	for len(out) < 4096 {
		if _, err := syscall.PtracePeekData(tid, uintptr(addr)+uintptr(len(out)), buf); err != nil {
			break
		}
		if i := bytes.IndexByte(buf, 0); i >= 0 {
			out = append(out, buf[:i]...)
			return string(out)
		}
		out = append(out, buf...)
	}
	return string(out)
}
