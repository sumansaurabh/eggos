package kernel

import (
	"unsafe"

	"github.com/icexin/eggos/drivers/multiboot"
	"github.com/icexin/eggos/kernel/sys"
	"gvisor.dev/gvisor/pkg/abi/linux"
)

var KernelArgs []string

// KernelArgs returns the parsed kernel arguments.
func KernelArgs() []string {
	return KernelArgs
}

//go:nosplit
func envput(pbuf *[]byte, v uintptr) uintptr {
	buf := *pbuf
	p := unsafe.Pointer(&buf[0])
	// *p = v
	*(*uintptr)(p) = v
	// advance buffer
	*pbuf = buf[unsafe.Sizeof(v):]
	// return p
	return uintptr(unsafe.Pointer(&buf[0]))
}

// envptr used to alloc an *uintptr
//go:nosplit
func envptr(pbuf *[]byte) *uintptr {
	return (*uintptr)(unsafe.Pointer(envput(pbuf, 0)))
}

//go:nosplit
func envdup(pbuf *[]byte, s string) uintptr {
	buf := *pbuf
	copy(buf, s)
	*pbuf = buf[len(s):]
	return uintptr(unsafe.Pointer(&buf[0]))
}

//go:nosplit
func prepareArgs(sp uintptr) {
	buf := sys.UnsafeBuffer(sp, 256)

	var argc uintptr = 1
	// put argc slot
	envput(&buf, argc)
	arg0 := envptr(&buf)
	// end of args
	envput(&buf, 0)

	envTerm := envptr(&buf)
	envGoDebug := envptr(&buf)
	putKernelArgs(&buf)
	// end of env
	envput(&buf, 0)

	// put auxillary vector
	envput(&buf, linux.AT_PAGESZ)
	envput(&buf, sys.PageSize)
	envput(&buf, linux.AT_NULL)
	envput(&buf, 0)

	*arg0 = envdup(&buf, "eggos\x00")
	*envTerm = envdup(&buf, "TERM=xterm\x00")
	*envGoDebug = envdup(&buf, "GODEBUG=asyncpreemptoff=1\x00")
}

// SetArgs sets os.Args from the parsed kernel arguments.
func SetArgs(args []string) {
	os.Args = args
}

//go:nosplit
func putKernelArgs(pbuf *[]byte) uintptr {
	var cnt uintptr
	info := multiboot.BootInfo
	var flag = info.Flags
	if flag&multiboot.FlagInfoCmdline == 0 {
		return 0
	}
	cmdline := info.CmdLine()
	if cmdline == "" {
		return cnt
	}

	// Split the command line string into arguments
	args := splitCmdLine(cmdline)
	for _, arg := range args {
		kernelArgs = append(kernelArgs, arg)
		cnt++
	}
	return cnt
}

// splitCmdLine splits a command line string into arguments.
// It handles spaces as delimiters and supports quoted arguments (not implemented yet).
//go:nosplit
func splitCmdLine(cmdline string) []string {
	var args []string
	start := 0
	inQuote := false

	for i, r := range cmdline {
		if r == ' ' && !inQuote {
			if i > start {
				args = append(args, cmdline[start:i])
			}
			start = i + 1
		} else if r == '"' {
			inQuote = !inQuote
		}
	}

	if start < len(cmdline) {
		args = append(args, cmdline[start:])
	}
	return args
}

//go:nosplit
func strtok(pos *uintptr) uintptr {
	addr := *pos

	// skip spaces
	for {
		ch := bytedef(addr)
		if ch == 0 {
			return 0
		}
		if ch != ' ' {
			break
		}
		addr++
	}
	ret := addr
	// scan util read space and \0
	for {
		ch := bytedef(addr)
		if ch == ' ' {
			*(*byte)(unsafe.Pointer(addr)) = 0
			addr++
			break
		}
		if ch == 0 {
			break
		}
		addr++
	}
	*pos = addr
	return ret
}

//go:nosplit
func bytedef(addr uintptr) byte {
	return *(*byte)(unsafe.Pointer(addr))
}

