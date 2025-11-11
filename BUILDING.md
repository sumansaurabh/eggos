# Building eggos from Source

This document provides comprehensive instructions for building eggos from source, including detailed information about the cross-compiler setup required for bootloader development.

## Table of Contents

- [Quick Start](#quick-start)
- [Build System Overview](#build-system-overview)
- [Cross-Compiler Setup](#cross-compiler-setup)
- [Build Targets](#build-targets)
- [Architecture Details](#architecture-details)
- [Troubleshooting](#troubleshooting)

## Quick Start

For most users who just want to build and run eggos:

```bash
# Install dependencies
$ go get github.com/magefile/mage

# Build and run
$ mage qemu
```

## Build System Overview

eggos uses [Mage](https://magefile.org/) as its build system. The build configuration is defined in `magefile.go`. The build process involves several stages:

1. **Bootloader Compilation** - Compiles the multiboot bootloader and 64-bit boot code
2. **Kernel Building** - Builds the Go kernel using the `egg` tool
3. **Linking** - Links everything together into bootable ELF files

### Key Build Targets

- `mage kernel` - Build the Go kernel (kernel.elf)
- `mage multiboot` - Build the multiboot bootloader (multiboot.elf)
- `mage qemu` - Build and run in QEMU
- `mage iso` - Create a bootable ISO image
- `mage clean` - Clean build artifacts

## Cross-Compiler Setup

### Why Do I Need a Cross-Compiler?

The eggos bootloader requires compilation in **both 32-bit and 64-bit modes**:

- **32-bit mode (`-m32`)**: The multiboot bootloader (`multiboot_header.S`, `multiboot.c`) must comply with the [Multiboot specification](https://www.gnu.org/software/grub/manual/multiboot/multiboot.html), which requires 32-bit code
- **64-bit mode (`-m64`)**: The boot64 stage (`boot64.S`, `boot64main.c`) sets up x86-64 long mode and must be compiled as 64-bit code

**Important:** You only need this setup if you're modifying the bootloader files in the `boot/` directory. Regular kernel development doesn't require special compiler configuration.

### Platform-Specific Setup

#### Linux (Ubuntu/Debian)

On Linux, the native GCC can be configured to support both modes using multilib:

```bash
# Install build essentials
$ sudo apt-get update
$ sudo apt-get install build-essential

# Install multilib support for 32-bit and 64-bit compilation
$ sudo apt-get install gcc-multilib g++-multilib

# Verify both modes work
$ gcc -m32 --version  # Should succeed
$ gcc -m64 --version  # Should succeed
```

**Testing your setup:**
```bash
# Test 32-bit compilation
$ echo 'int main() { return 0; }' | gcc -m32 -x c - -o test32
$ file test32  # Should show "ELF 32-bit"

# Test 64-bit compilation
$ echo 'int main() { return 0; }' | gcc -m64 -x c - -o test64
$ file test64  # Should show "ELF 64-bit"
```

#### macOS

Modern macOS systems don't support 32-bit compilation with the native clang compiler. You need to install a cross-compiler toolchain:

```bash
# Install Homebrew if you haven't already
# See https://brew.sh

# Install the x86_64-elf toolchain
$ brew install x86_64-elf-gcc x86_64-elf-binutils x86_64-elf-gdb

# Verify installation
$ x86_64-elf-gcc --version
$ x86_64-elf-ld --version
```

The `magefile.go` will automatically detect and use the `x86_64-elf-` toolchain on macOS.

#### Other Systems / Custom Toolchain

If you're on a different system or want to build your own cross-compiler:

1. **Build a cross-compiler** following the [OSDev Wiki GCC Cross-Compiler guide](https://wiki.osdev.org/GCC_Cross-Compiler)

2. **Set the TOOLPREFIX environment variable:**
   ```bash
   # If your compiler is named i686-elf-gcc
   $ export TOOLPREFIX=i686-elf-
   
   # Or for x86_64-elf-gcc
   $ export TOOLPREFIX=x86_64-elf-
   
   # Then build
   $ mage multiboot
   ```

### How the Build System Detects Your Toolchain

The `magefile.go` includes automatic toolchain detection in the `detectToolPrefix()` function. It checks for toolchains in this order:

1. `TOOLPREFIX` environment variable (if set)
2. `x86_64-elf-gcc` (common on macOS)
3. `i386-elf-gcc` (alternative cross-compiler)
4. Native `gcc` (Linux with multilib)

If no compatible toolchain is found, you'll see an error message with instructions.

## Build Targets

### Kernel Target

```bash
$ mage kernel
```

Builds the Go kernel (`kernel.elf`) using the `egg` tool. This is the main eggos kernel compiled from Go source code.

**What it does:**
- Builds the `egg` tool if needed
- Compiles the Go kernel with appropriate tags and flags
- Generates `kernel.elf`

### Multiboot Target

```bash
$ mage multiboot
```

Builds the multiboot-compliant bootloader (`multiboot.elf`).

**What it does:**
1. Compiles `boot64.S` and `boot64main.c` with `-m64` (64-bit mode)
2. Links them into `boot64.elf`
3. Compiles `multiboot_header.S` and `multiboot.c` with `-m32` (32-bit mode)
4. Links everything together with `boot64.elf` embedded as binary data
5. Generates `multiboot.elf`

### QEMU Targets

```bash
# Run in QEMU (normal mode)
$ mage qemu

# Run in QEMU with GDB debugging
$ mage qemudebug

# Run with graphics enabled
$ QEMU_GRAPHIC=1 mage qemu

# Run with acceleration (macOS)
$ QEMU_ACCEL=1 mage qemu
```

### ISO Target

```bash
$ mage iso
```

Creates a bootable ISO image (`eggos.iso`) that can be:
- Burned to a CD/DVD
- Used with USB boot tools like [Ventoy](https://github.com/ventoy/Ventoy)
- Run on bare metal hardware

## Architecture Details

### Boot Process

The eggos boot process follows this sequence:

```
GRUB/Multiboot Loader
    ↓
multiboot_header.S (32-bit)
    ↓
multiboot.c (32-bit)
    ↓ (loads and jumps to)
boot64.S (transitions to 64-bit)
    ↓
boot64main.c (64-bit)
    ↓
Go Kernel (64-bit)
```

### Why Two Stages?

1. **Multiboot Stage (32-bit)**: The Multiboot specification requires the bootloader to start in 32-bit protected mode. This stage:
   - Provides the multiboot header that GRUB recognizes
   - Receives boot information from GRUB
   - Loads the 64-bit boot stage

2. **Boot64 Stage (64-bit)**: This stage:
   - Sets up page tables for 64-bit mode
   - Enables PAE (Physical Address Extension)
   - Switches the CPU to long mode (64-bit)
   - Loads and jumps to the Go kernel

### File Structure

```
boot/
├── multiboot_header.S    # Multiboot header (32-bit)
├── multiboot.c           # Multiboot loader (32-bit)
├── multiboot.h           # Multiboot definitions
├── boot64.S              # 64-bit mode setup (64-bit)
├── boot64main.c          # 64-bit boot main (64-bit)
├── elf.h                 # ELF format definitions
└── grub.cfg              # GRUB configuration sample
```

## Troubleshooting

### Error: "Couldn't find an i386-*-elf or x86_64-*-elf version of GCC/binutils"

**Cause:** The build system cannot find a compatible toolchain.

**Solutions:**
- **Linux:** Install `gcc-multilib` and `g++-multilib`
- **macOS:** Install `x86_64-elf-gcc` via Homebrew
- **Custom:** Set the `TOOLPREFIX` environment variable

### Error: "gcc: error: unrecognized command line option '-m32'"

**Cause:** Your GCC doesn't support 32-bit compilation.

**Solutions:**
- **Linux:** Install `gcc-multilib`
- **macOS:** Use `x86_64-elf-gcc` instead of native clang
- Verify with: `gcc -m32 --help`

### Error: "ld: cannot find -lgcc"

**Cause:** Missing 32-bit GCC libraries.

**Solution (Linux):**
```bash
$ sudo apt-get install gcc-multilib lib32gcc-s1
```

### Compilation succeeds but linking fails

**Cause:** Mismatched toolchain components (gcc vs ld).

**Solution:** Ensure you have the complete toolchain:
```bash
# Linux
$ sudo apt-get install binutils gcc-multilib

# macOS
$ brew install x86_64-elf-binutils x86_64-elf-gcc
```

### Go version errors

**Error:** "warning: max supported go version go1.16.x"

**Cause:** eggos requires Go 1.16.x specifically.

**Solution:** Install Go 1.16.x alongside your current version:
```bash
$ go install golang.org/dl/go1.16.15@latest
$ go1.16.15 download

# Use with egg
$ GOROOT=$(go1.16.15 env GOROOT) egg build
```

See [FAQ.md](FAQ.md) for more details.

### QEMU not found

**Error:** "qemu-system-x86_64 command not found"

**Solution:**
```bash
# Ubuntu/Debian
$ sudo apt-get install qemu-system-x86

# macOS
$ brew install qemu
```

## Advanced Topics

### Custom Compiler Flags

You can customize compiler flags by modifying `magefile.go`:

```go
var (
    CFLAGS  = initCflags()  // C compiler flags
    LDFLAGS = initLdflags() // Linker flags
)
```

### Building for Different Architectures

Currently, eggos supports x86-64. The build system is designed to potentially support other architectures in the future (see Roadmap in README.md).

### Debugging the Bootloader

To debug the bootloader with GDB:

```bash
# Terminal 1: Start QEMU in debug mode
$ mage qemudebug

# Terminal 2: Connect GDB
$ x86_64-elf-gdb multiboot.elf
(gdb) target remote :1234
(gdb) break multiboot_entry
(gdb) continue
```

## Additional Resources

- [Multiboot Specification](https://www.gnu.org/software/grub/manual/multiboot/multiboot.html)
- [OSDev Wiki](https://wiki.osdev.org/)
- [GCC Cross-Compiler Guide](https://wiki.osdev.org/GCC_Cross-Compiler)
- [x86-64 Architecture](https://wiki.osdev.org/X86-64)
- [eggos FAQ](FAQ.md)

## Getting Help

If you encounter issues not covered here:

1. Check the [FAQ](FAQ.md)
2. Search [existing issues](https://github.com/icexin/eggos/issues)
3. Open a new issue with:
   - Your OS and version
   - GCC version (`gcc --version`)
   - Complete error message
   - Steps to reproduce
