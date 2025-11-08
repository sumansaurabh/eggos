# Command Line Arguments Support for os.Args

## Overview

This implementation adds support for kernel command line arguments that are accessible via `os.Args` in the eggos kernel. Previously, `os.Args` only contained `["eggos"]`. Now it can include additional arguments passed via QEMU's `-append` parameter.

## Changes Made

### 1. Kernel Changes (`kernel/env.go`)

Modified the `prepareArgs()` function to:
- Reserve space for argc at the beginning
- Add arg0 ("eggos") as the first argument
- Call `putKernelArgs()` to parse and add command line arguments from multiboot
- Update argc to reflect the total count (1 + number of cmdline args)

**Key Change**: Command line arguments are now added to the args array (for `os.Args`) instead of the environment variables array.

### 2. Egg Tool Enhancement (`cmd/egg/cmd/run.go`)

Added a new `--append` / `-a` flag to the `egg run` command:
- Allows users to easily pass kernel arguments
- Automatically adds the `-append` parameter to QEMU

## Usage

### Method 1: Using the egg tool with --append flag

```bash
# Build and run with arguments
egg run kernel.elf --append "arg1 arg2 arg3"

# Or using the short flag
egg run kernel.elf -a "debug verbose level=3"
```

### Method 2: Using QEMU directly

```bash
# Set QEMU_OPTS environment variable
export QEMU_OPTS="-append 'arg1 arg2 arg3'"
egg run kernel.elf

# Or with mage
QEMU_OPTS="-append 'debug mode=test'" mage qemu
```

### Method 3: Direct QEMU invocation

```bash
qemu-system-x86_64 \
  -kernel multiboot.elf \
  -initrd kernel.elf \
  -append "arg1 arg2 arg3" \
  -m 256M \
  -nographic
```

## Example

In your kernel application (e.g., `app/kmain/main.go`):

```go
package main

import (
    "os"
    _ "github.com/icexin/eggos"
    "github.com/icexin/eggos/log"
)

func main() {
    log.Infof("[runtime] os.Args: %v", os.Args)
    
    // Process arguments
    for i, arg := range os.Args {
        log.Infof("  Args[%d]: %s", i, arg)
    }
}
```

### Expected Output

When running with: `egg run kernel.elf -a "debug verbose level=3"`

```
[runtime] os.Args: [eggos debug verbose level=3]
  Args[0]: eggos
  Args[1]: debug
  Args[2]: verbose
  Args[3]: level=3
```

## Implementation Details

### Argument Parsing

The `putKernelArgs()` function in `kernel/env.go`:
1. Reads the command line string from multiboot info structure
2. Tokenizes the string by spaces using `strtok()`
3. Adds each token as a pointer to the args array
4. Returns the count of arguments parsed

### Memory Layout

The args are set up in memory following the standard Linux convention:
```
[argc]
[argv[0]] -> "eggos\0"
[argv[1]] -> "arg1\0"
[argv[2]] -> "arg2\0"
...
[NULL]
[envp[0]] -> "TERM=xterm\0"
[envp[1]] -> "GODEBUG=asyncpreemptoff=1\0"
[NULL]
[auxv...]
```

## Testing

### Test 1: No Arguments (Backward Compatibility)
```bash
egg run kernel.elf
# Expected: os.Args = ["eggos"]
```

### Test 2: Single Argument
```bash
egg run kernel.elf -a "debug"
# Expected: os.Args = ["eggos", "debug"]
```

### Test 3: Multiple Arguments
```bash
egg run kernel.elf -a "arg1 arg2 arg3"
# Expected: os.Args = ["eggos", "arg1", "arg2", "arg3"]
```

### Test 4: Arguments with Special Values
```bash
egg run kernel.elf -a "key=value mode=test level=3"
# Expected: os.Args = ["eggos", "key=value", "mode=test", "level=3"]
```

## Notes

- Arguments are space-separated
- The first argument (argv[0]) is always "eggos"
- Arguments are parsed from the multiboot command line field
- The implementation maintains backward compatibility - if no arguments are provided, os.Args contains only ["eggos"]

## Related Files

- `kernel/env.go` - Main implementation of argument parsing
- `cmd/egg/cmd/run.go` - Egg tool enhancement for --append flag
- `drivers/multiboot/info.go` - Multiboot info structure definition
- `boot/multiboot.h` - Multiboot specification header

## References

- GitHub Issue #70: kernel: add command line arguments for `os.Args`
- Multiboot Specification: https://www.gnu.org/software/grub/manual/multiboot/multiboot.html
