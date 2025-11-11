# Command Line Arguments Support

## Overview

The eggos kernel now supports command line arguments that are accessible via `os.Args` in your Go programs running on the kernel.

## Usage

### Passing Arguments

Use the `-a` or `--append` flag with the `egg run` command to pass command line arguments to your kernel:

```bash
egg run kernel.elf -a "arg1 arg2 arg3"
```

Or with the long form:

```bash
egg run kernel.elf --append "arg1 arg2 arg3"
```

### Accessing Arguments in Your Code

In your Go program, you can access the arguments using the standard `os.Args` slice:

```go
package main

import (
    "fmt"
    "os"
)

func main() {
    fmt.Printf("Program name: %s\n", os.Args[0])
    fmt.Printf("Number of arguments: %d\n", len(os.Args)-1)
    
    for i, arg := range os.Args[1:] {
        fmt.Printf("Argument %d: %s\n", i+1, arg)
    }
}
```

### Example

Running the kernel with arguments:

```bash
egg run kernel.elf -a "hello world test"
```

Will result in `os.Args` containing:

```go
os.Args = []string{"eggos", "hello", "world", "test"}
```

## Implementation Details

- Arguments are passed to QEMU via the `-append` parameter
- The multiboot bootloader passes these arguments to the kernel via the command line field
- The kernel parses these arguments during initialization and populates `os.Args`
- Arguments are space-separated
- The first element of `os.Args` is always "eggos" (the program name)

## Compatibility

- Works with `.elf` kernel files
- Backward compatible - if no arguments are provided, `os.Args` will contain only `["eggos"]`
- Arguments with spaces should be quoted in the shell command

## Related

- GitHub Issue #70: kernel: add command line arguments for `os.Args`
- Multiboot specification command line support
