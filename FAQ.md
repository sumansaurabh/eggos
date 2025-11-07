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

### How do I set up the cross-compiler for building multiboot.elf?

The build system requires a cross-compiler that supports both 32-bit (`-m32`) and 64-bit (`-m64`) compilation modes. The recommended approach is to use `x86_64-elf-gcc`.

For detailed instructions on setting up the cross-compiler for your platform, see: [docs/cross-compiler-setup.md](docs/cross-compiler-setup.md)

Quick setup by platform:
- **macOS:** `brew install x86_64-elf-gcc x86_64-elf-binutils`
- **Ubuntu/Debian:** `sudo apt-get install gcc-multilib` or build x86_64-elf-gcc from source
- **Other platforms:** See the full guide linked above
