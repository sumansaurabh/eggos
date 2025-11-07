# Cross-Compiler Setup Guide

This guide explains how to set up a cross-compiler toolchain for building eggos, specifically for compiling the multiboot bootloader components.

## Why Do You Need a Cross-Compiler?

The eggos build process requires compiling both 32-bit and 64-bit x86 code:

- **32-bit mode (`-m32`)**: Used for the initial multiboot bootloader (`multiboot.c`, `multiboot_header.S`)
- **64-bit mode (`-m64`)**: Used for the 64-bit boot code (`boot64.S`, `boot64main.c`)

The multiboot specification requires the bootloader to start in 32-bit protected mode, then transition to 64-bit long mode before jumping to the Go kernel.

## Platform-Specific Instructions

### macOS

On macOS, the native `gcc` (which is actually `clang`) doesn't support cross-compilation to ELF format. You need to install a dedicated x86_64-elf toolchain:

```bash
# Install cross-compiler toolchain
brew install x86_64-elf-binutils x86_64-elf-gcc x86_64-elf-gdb

# Install other dependencies
brew install qemu
go get github.com/magefile/mage
```

The `x86_64-elf-gcc` compiler supports both `-m32` and `-m64` flags, allowing it to compile both 32-bit and 64-bit x86 code.

### Ubuntu/Debian

On Ubuntu and Debian-based systems, the native `gcc` in `build-essential` already supports both 32-bit and 64-bit compilation:

```bash
# Install build tools
sudo apt-get install build-essential qemu

# Install 32-bit development libraries (required for -m32)
sudo apt-get install gcc-multilib g++-multilib

# Install mage
go get github.com/magefile/mage
```

The `gcc-multilib` package provides the necessary libraries and headers for 32-bit compilation on a 64-bit system.

### Fedora/RHEL/CentOS

```bash
# Install build tools
sudo dnf install gcc gcc-c++ make qemu-system-x86

# Install 32-bit development libraries
sudo dnf install glibc-devel.i686 libgcc.i686

# Install mage
go get github.com/magefile/mage
```

### Arch Linux

```bash
# Install build tools
sudo pacman -S base-devel qemu

# Install multilib support for 32-bit compilation
# First, enable the [multilib] repository in /etc/pacman.conf
# Then install:
sudo pacman -S multilib-devel

# Install mage
go get github.com/magefile/mage
```

### Building from Source (Advanced)

If you need to build a cross-compiler from source (e.g., for other Linux distributions), follow these steps:

#### Prerequisites

```bash
# Install build dependencies
# For Debian/Ubuntu:
sudo apt-get install build-essential bison flex libgmp3-dev libmpc-dev libmpfr-dev texinfo

# For Fedora/RHEL:
sudo dnf install gcc gcc-c++ make bison flex gmp-devel libmpc-devel mpfr-devel texinfo
```

#### Build binutils

```bash
export PREFIX="$HOME/opt/cross"
export TARGET=x86_64-elf
export PATH="$PREFIX/bin:$PATH"

# Download and build binutils
cd /tmp
wget https://ftp.gnu.org/gnu/binutils/binutils-2.37.tar.gz
tar xf binutils-2.37.tar.gz
mkdir build-binutils
cd build-binutils
../binutils-2.37/configure --target=$TARGET --prefix="$PREFIX" --with-sysroot --disable-nls --disable-werror
make -j$(nproc)
make install
```

#### Build GCC

```bash
# Download and build GCC
cd /tmp
wget https://ftp.gnu.org/gnu/gcc/gcc-11.2.0/gcc-11.2.0.tar.gz
tar xf gcc-11.2.0.tar.gz
mkdir build-gcc
cd build-gcc
../gcc-11.2.0/configure --target=$TARGET --prefix="$PREFIX" --disable-nls --enable-languages=c,c++ --without-headers
make -j$(nproc) all-gcc
make -j$(nproc) all-target-libgcc
make install-gcc
make install-target-libgcc
```

#### Update your PATH

Add this to your `~/.bashrc` or `~/.zshrc`:

```bash
export PATH="$HOME/opt/cross/bin:$PATH"
```

## Verifying Your Setup

After installation, verify that your toolchain is correctly configured:

### Check GCC

```bash
# For macOS (cross-compiler)
x86_64-elf-gcc --version
x86_64-elf-objdump -i | grep elf32-i386

# For Linux (native gcc)
gcc --version
gcc -m32 -v
gcc -m64 -v
```

### Check that both 32-bit and 64-bit modes work

Create a test file `test.c`:

```c
int main() {
    return 0;
}
```

Test compilation:

```bash
# For macOS
x86_64-elf-gcc -m32 -c test.c -o test32.o
x86_64-elf-gcc -m64 -c test.c -o test64.o
file test32.o  # Should show: ELF 32-bit
file test64.o  # Should show: ELF 64-bit

# For Linux
gcc -m32 -c test.c -o test32.o
gcc -m64 -c test.c -o test64.o
file test32.o  # Should show: ELF 32-bit
file test64.o  # Should show: ELF 64-bit
```

## Custom Toolchain Prefix

If your toolchain uses a different prefix (e.g., `i386-elf-gcc` or `i686-elf-gcc`), you can set the `TOOLPREFIX` environment variable:

```bash
export TOOLPREFIX=i386-elf-
mage multiboot
```

The build system will automatically detect the following prefixes in order:
1. `$TOOLPREFIX` (if set)
2. `x86_64-elf-`
3. `i386-elf-`
4. `` (empty, uses system gcc)

## Building the Multiboot Bootloader

Once your toolchain is set up, you can build the multiboot bootloader:

```bash
# Build just the multiboot bootloader
mage multiboot

# Or build and run the full kernel
mage qemu
```

## Understanding the Build Process

The multiboot build process involves several steps:

1. **Compile boot64.S** (64-bit assembly): Transition code from 32-bit to 64-bit mode
   ```bash
   x86_64-elf-gcc -m64 -c boot/boot64.S
   ```

2. **Compile boot64main.c** (64-bit C): Entry point for 64-bit mode
   ```bash
   x86_64-elf-gcc -m64 -c boot/boot64main.c
   ```

3. **Link boot64.elf** (64-bit ELF): Combined 64-bit bootloader
   ```bash
   x86_64-elf-ld -Ttext 0x3200000 -m elf_x86_64 -o boot64.elf boot64.o boot64main.o
   ```

4. **Compile multiboot.c** (32-bit C): Initial bootloader that loads boot64.elf
   ```bash
   x86_64-elf-gcc -m32 -c boot/multiboot.c
   ```

5. **Compile multiboot_header.S** (32-bit assembly): Multiboot header and entry point
   ```bash
   x86_64-elf-gcc -m32 -c boot/multiboot_header.S
   ```

6. **Link multiboot.elf** (32-bit ELF with embedded 64-bit ELF): Final bootloader
   ```bash
   x86_64-elf-ld -Ttext 0x3300000 -m elf_i386 -o multiboot.elf \
     multiboot.o multiboot_header.o -b binary boot64.elf
   ```

The final `multiboot.elf` is a 32-bit ELF that contains the 64-bit `boot64.elf` as embedded binary data.

## Troubleshooting

### Error: "Couldn't find an i386-*-elf or x86_64-*-elf version of GCC/binutils"

This means the build system couldn't find a suitable compiler. Make sure you've installed the toolchain and it's in your PATH.

### Error: "fatal error: bits/libc-header-start.h: No such file or directory"

On Linux, you need to install 32-bit development libraries:
```bash
# Ubuntu/Debian
sudo apt-get install gcc-multilib

# Fedora/RHEL
sudo dnf install glibc-devel.i686
```

### Error: "cannot find -lgcc" when using -m32

Install the 32-bit GCC libraries:
```bash
# Ubuntu/Debian
sudo apt-get install lib32gcc-s1

# Fedora/RHEL
sudo dnf install libgcc.i686
```

### macOS: "ld: unknown option: -m"

You're using the system `ld` instead of the cross-compiler's `ld`. Make sure the cross-compiler's bin directory is first in your PATH:
```bash
export PATH="/usr/local/opt/x86_64-elf-binutils/bin:$PATH"
```

## Additional Resources

- [OSDev Wiki - GCC Cross-Compiler](https://wiki.osdev.org/GCC_Cross-Compiler)
- [OSDev Wiki - Bare Bones](https://wiki.osdev.org/Bare_Bones)
- [Multiboot Specification](https://www.gnu.org/software/grub/manual/multiboot/multiboot.html)
- [eggos Documentation](./README.md)

## Summary

- **macOS**: Use `x86_64-elf-gcc` from Homebrew (supports both `-m32` and `-m64`)
- **Linux**: Use native `gcc` with `gcc-multilib` package (supports both `-m32` and `-m64`)
- **Custom**: Set `TOOLPREFIX` environment variable if using a different toolchain prefix
- **Verify**: Test that your compiler supports both 32-bit and 64-bit modes before building
