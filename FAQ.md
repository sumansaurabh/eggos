# Frequently Asked Questions

## General Questions

### What version of go does this project require?

This project requires anything within the `go 1.16.x` range of versions. Anything newer simply wont work, see: [issue 92](https://github.com/icexin/eggos/issues/92)


### Does this mean I have to downgrade go?

Nope. You can install [multiple versions](https://go.dev/doc/manage-install#installing-multiple) of go, which can be used with `egg` as per:

```bash
$ GOROOT=$(go1.16.13 env GOROOT) egg build
```

## Build and Compilation

### How do I set up the cross-compiler for building multiboot.elf?

The multiboot bootloader requires a GCC toolchain that supports both 32-bit (`-m32`) and 64-bit (`-m64`) compilation modes. This is because:

- The multiboot header and initial bootloader run in 32-bit protected mode
- The boot64 code transitions to and runs in 64-bit long mode

**Quick Setup:**

- **macOS**: Install `x86_64-elf-gcc` via Homebrew (supports both modes)
  ```bash
  brew install x86_64-elf-binutils x86_64-elf-gcc
  ```

- **Linux**: Use native `gcc` with multilib support
  ```bash
  # Ubuntu/Debian
  sudo apt-get install build-essential gcc-multilib g++-multilib
  
  # Fedora/RHEL
  sudo dnf install gcc gcc-c++ glibc-devel.i686
  ```

For detailed instructions, platform-specific guides, troubleshooting, and building from source, see the [Cross-Compiler Setup Guide](docs/cross-compiler-setup.md).

### Can I use a different toolchain prefix?

Yes! If your cross-compiler uses a different prefix (e.g., `i386-elf-gcc`), set the `TOOLPREFIX` environment variable:

```bash
export TOOLPREFIX=i386-elf-
mage multiboot
```

The build system automatically detects these prefixes in order: `$TOOLPREFIX`, `x86_64-elf-`, `i386-elf-`, or system `gcc`.
