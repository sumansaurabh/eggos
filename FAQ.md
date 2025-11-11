# Frequently Asked Questions

## General Questions

### What version of go does this project require?

This project requires anything within the `go 1.16.x` range of versions. Anything newer simply wont work, see: [issue 92](https://github.com/icexin/eggos/issues/92)


### Does this mean I have to downgrade go?

Nope. You can install [multiple versions](https://go.dev/doc/manage-install#installing-multiple) of go, which can be used with `egg` as per:

```bash
$ GOROOT=$(go1.16.13 env GOROOT) egg build
```

## Build System Questions

### How do I set up the cross compiler for building multiboot.elf?

> **📖 For comprehensive build documentation, see [BUILDING.md](BUILDING.md)**

**Quick Reference:**

| Platform | Command | Notes |
|----------|---------|-------|
| **Linux (Ubuntu/Debian)** | `sudo apt-get install gcc-multilib g++-multilib` | Native GCC with multilib support |
| **macOS** | `brew install x86_64-elf-gcc x86_64-elf-binutils` | Cross-compiler toolchain |
| **Custom Toolchain** | `export TOOLPREFIX=your-prefix-` | Set environment variable |

The eggos build system requires a GCC toolchain that supports both 32-bit and 64-bit compilation modes. This is because:

- The **multiboot loader** (`multiboot_header.S` and `multiboot.c`) must be compiled in 32-bit mode (`-m32`) to comply with the Multiboot specification
- The **64-bit bootloader** (`boot64.S` and `boot64main.c`) must be compiled in 64-bit mode (`-m64`) to set up long mode

The `magefile.go` automatically detects the appropriate toolchain on your system. Here's how to set it up for different platforms:

#### Linux (Ubuntu/Debian)

On Linux, you can use the native GCC with multilib support:

```bash
# Install GCC with 32-bit support
$ sudo apt-get update
$ sudo apt-get install build-essential gcc-multilib g++-multilib

# Verify both modes are supported
$ gcc -m32 --version  # Should work
$ gcc -m64 --version  # Should work
```

The native GCC on most Linux distributions supports both `-m32` and `-m64` flags out of the box once multilib is installed.

#### macOS

On macOS, you need to install a cross-compiler toolchain since the native clang doesn't support the `-m32` flag on modern systems:

```bash
# Install the x86_64-elf toolchain via Homebrew
$ brew install x86_64-elf-gcc x86_64-elf-binutils x86_64-elf-gdb

# Verify installation
$ x86_64-elf-gcc --version
```

The `magefile.go` will automatically detect and use `x86_64-elf-gcc` on macOS.

#### Other Systems

If you're on a different system or want to use a custom toolchain, you can:

1. Build a cross-compiler following the [OSDev Wiki instructions](https://wiki.osdev.org/GCC_Cross-Compiler)
2. Set the `TOOLPREFIX` environment variable to specify your toolchain prefix:

```bash
# Example: if your compiler is named i686-elf-gcc
$ export TOOLPREFIX=i686-elf-
$ mage multiboot
```

#### Verifying Your Setup

To verify your cross-compiler is properly configured:

```bash
# The magefile will check for a compatible toolchain
$ mage multiboot

# If successful, you should see compilation of both 32-bit and 64-bit code
# If it fails, you'll see an error message about missing i386/x86_64-elf toolchain
```

#### Troubleshooting

**Error: "Couldn't find an i386-*-elf or x86_64-*-elf version of GCC/binutils"**

This means the build system couldn't find a compatible toolchain. Solutions:
- On Linux: Install `gcc-multilib` as shown above
- On macOS: Install `x86_64-elf-gcc` via Homebrew
- Set `TOOLPREFIX` environment variable if using a custom toolchain

**Error: "gcc: error: unrecognized command line option '-m32'"**

Your GCC doesn't support 32-bit compilation. On Linux, install `gcc-multilib`. On macOS, use the x86_64-elf-gcc toolchain instead of native clang.

**Compilation works but linking fails**

Make sure you have the complete binutils package installed (`ld`, `objdump`, etc.) with the same prefix as your GCC.
