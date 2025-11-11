# Command Line Arguments Example

This example demonstrates how to use command line arguments with eggos kernel via `os.Args`.

## Overview

The eggos kernel supports passing command line arguments to your Go programs running on bare metal. Arguments are passed through the multiboot bootloader and are accessible via the standard `os.Args` slice.

## Building

```bash
# From the project root
mage egg
cd app/examples/args
../../../egg build -o kernel.elf
```

## Running

### Without Arguments

```bash
../../../egg run kernel.elf
```

Expected output:
```
Program name: eggos
Number of arguments: 0
All arguments: [eggos]

No arguments provided.
Usage: egg run kernel.elf -a "arg1 arg2 arg3"
```

### With Arguments

```bash
../../../egg run kernel.elf -a "hello world test"
```

Expected output:
```
Program name: eggos
Number of arguments: 3
All arguments: [eggos hello world test]

Arguments received:
  Argument 1: hello
  Argument 2: world
  Argument 3: test
```

### With Multiple Arguments

```bash
../../../egg run kernel.elf -a "arg1 arg2 arg3 arg4 arg5"
```

Expected output:
```
Program name: eggos
Number of arguments: 5
All arguments: [eggos arg1 arg2 arg3 arg4 arg5]

Arguments received:
  Argument 1: arg1
  Argument 2: arg2
  Argument 3: arg3
  Argument 4: arg4
  Argument 5: arg5
```

## How It Works

1. **User passes arguments**: Using the `-a` or `--append` flag with `egg run`
2. **QEMU receives arguments**: The egg tool passes them to QEMU via `-append` parameter
3. **Multiboot bootloader**: Passes the command line to the kernel via the multiboot info structure
4. **Kernel parses arguments**: The `kernel/env.go` file contains:
   - `prepareArgs()` - Sets up the argument stack for Go runtime
   - `putKernelArgs()` - Extracts arguments from multiboot command line
   - `strtok()` - Tokenizes space-separated arguments
5. **Go runtime**: Populates `os.Args` with the parsed arguments

## Implementation Details

- Arguments are space-separated
- The first element of `os.Args` is always "eggos" (the program name)
- Arguments with spaces should be quoted in the shell command
- Backward compatible - if no arguments are provided, `os.Args` contains only `["eggos"]`

## Related Files

- `kernel/env.go` - Kernel-side argument parsing
- `cmd/egg/cmd/run.go` - CLI tool support for `-a/--append` flag
- `drivers/multiboot/info.go` - Multiboot info structure with Cmdline field
- `COMMAND_LINE_ARGS.md` - Complete documentation

## GitHub Issue

This example addresses GitHub Issue #70: kernel: add command line arguments for `os.Args`
