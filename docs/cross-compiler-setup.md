# Cross-Compiler Setup Guide

This guide explains how to set up a cross-compiler toolchain for building eggos, particularly for compiling `multiboot.elf` which requires both 32-bit and 64-bit compilation support.

## Why Do I Need a Cross-Compiler?

The eggos build process (see `magefile.go`) compiles code in both 32-bit and 64-bit modes:
- `boot64.S` and `boot64main.c` are compiled with `-m64` (magefile.go:63-64)
- `multiboot.c` and `multiboot_header.S` are compiled with `-m32` (magefile.go:74-75)

A standard system GCC may not support both modes or may not produce bare-metal ELF binaries. Therefore, you need a cross-compiler configured for bare-metal x86/x86_64 development.

## Toolchain Detection

The build system (magefile.go:173-197) automatically detects your toolchain in the following order:

1. Environment variable `TOOLPREFIX` (if set)
2. `x86_64-elf-gcc` and `x86_64-elf-binutils` (recommended)
3. `i386-elf-gcc` and `i386-elf-binutils`
4. System `gcc` and `binutils` (if they support `elf32-i386`)

**Recommended:** Use `x86_64-elf-gcc` as it supports both 32-bit (`-m32`) and 64-bit (`-m64`) modes out of the box.

## Platform-Specific Installation

### macOS

The easiest way to install the cross-compiler on macOS is via Homebrew:

```bash
# Install the x86_64-elf toolchain
brew install x86_64-elf-binutils x86_64-elf-gcc

# Optional: Install GDB for debugging
brew install x86_64-elf-gdb

# Install QEMU for running/testing
brew install qemu

# Install mage build tool
go install github.com/magefile/mage@latest
```

After installation, verify:
```bash
x86_64-elf-gcc --version
x86_64-elf-ld --version
x86_64-elf-objdump -i | grep elf32-i386  # Should show elf32-i386 support
```

### Ubuntu/Debian

On Ubuntu/Debian, you have two options:

#### Option 1: Use System GCC (Simple, but may have limitations)

```bash
# Install build essentials
sudo apt-get update
sudo apt-get install build-essential qemu-system-x86

# Install mage build tool
go install github.com/magefile/mage@latest
```

**Note:** System GCC should work if it supports multilib (both 32-bit and 64-bit). Verify with:
```bash
gcc -m32 -v  # Should not error
objdump -i | grep elf32-i386  # Should show elf32-i386
```

If you get errors about missing 32-bit support, install:
```bash
sudo apt-get install gcc-multilib g++-multilib
```

#### Option 2: Build x86_64-elf Cross-Compiler (Recommended for consistency)

Building from source ensures you have a properly configured bare-metal toolchain:

```bash
# Install prerequisites
sudo apt-get update
sudo apt-get install build-essential bison flex libgmp3-dev libmpc-dev \
    libmpfr-dev texinfo libisl-dev qemu-system-x86

# Set versions (check for latest stable versions)
export BINUTILS_VERSION=2.41
export GCC_VERSION=13.2.0
export PREFIX="$HOME/opt/cross"
export TARGET=x86_64-elf
export PATH="$PREFIX/bin:$PATH"

# Create working directory
mkdir -p ~/cross-compiler
cd ~/cross-compiler

# Download and build binutils
wget https://ftp.gnu.org/gnu/binutils/binutils-${BINUTILS_VERSION}.tar.xz
tar xf binutils-${BINUTILS_VERSION}.tar.xz
mkdir build-binutils
cd build-binutils
../binutils-${BINUTILS_VERSION}/configure --target=$TARGET --prefix="$PREFIX" \
    --with-sysroot --disable-nls --disable-werror
make -j$(nproc)
make install
cd ..

# Download and build GCC
wget https://ftp.gnu.org/gnu/gcc/gcc-${GCC_VERSION}/gcc-${GCC_VERSION}.tar.xz
tar xf gcc-${GCC_VERSION}.tar.xz
mkdir build-gcc
cd build-gcc
../gcc-${GCC_VERSION}/configure --target=$TARGET --prefix="$PREFIX" \
    --disable-nls --enable-languages=c,c++ --without-headers
make -j$(nproc) all-gcc
make -j$(nproc) all-target-libgcc
make install-gcc
make install-target-libgcc
cd ..

# Add to PATH permanently
echo 'export PATH="$HOME/opt/cross/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# Install mage build tool
go install github.com/magefile/mage@latest
```

Verify installation:
```bash
x86_64-elf-gcc --version
x86_64-elf-objdump -i | grep elf32-i386
```

### Fedora/RHEL/CentOS

```bash
# Install build essentials
sudo dnf groupinstall "Development Tools"
sudo dnf install qemu-system-x86

# For 32-bit support with system GCC
sudo dnf install glibc-devel.i686 libgcc.i686

# Install mage build tool
go install github.com/magefile/mage@latest
```

For a cross-compiler on Fedora/RHEL, follow the "Build from Source" instructions above.

### Arch Linux

```bash
# Install from official repositories
sudo pacman -S base-devel qemu-system-x86

# For cross-compiler, install from AUR
yay -S x86_64-elf-binutils x86_64-elf-gcc

# Or use system GCC with multilib
sudo pacman -S gcc-multilib

# Install mage build tool
go install github.com/magefile/mage@latest
```

## Verifying Your Setup

After installation, verify your toolchain supports both 32-bit and 64-bit modes:

```bash
# Check if toolchain is detected
cd /path/to/eggos
mage -v

# The detectToolPrefix function will print which toolchain it found
# You should see it using x86_64-elf-gcc, i386-elf-gcc, or gcc

# Test compilation manually
cd boot
${TOOLPREFIX}gcc -m32 -c multiboot_header.S  # Should succeed
${TOOLPREFIX}gcc -m64 -c boot64.S            # Should succeed
cd ..
```

## Building multiboot.elf

Once your cross-compiler is set up:

```bash
# Build only multiboot.elf
mage multiboot

# Or build and run
mage qemu
```

## Troubleshooting

### Error: "Couldn't find an i386-*-elf or x86_64-*-elf version of GCC/binutils"

This means the build system couldn't find a suitable toolchain. Solutions:

1. Install `x86_64-elf-gcc` using the platform-specific instructions above
2. If you have a cross-compiler with a different prefix, set the `TOOLPREFIX` environment variable:
   ```bash
   export TOOLPREFIX="i686-elf-"
   mage multiboot
   ```

### Error: "gcc: error: unrecognized command line option '-m32'"

Your GCC doesn't support 32-bit compilation. Solutions:

- **Ubuntu/Debian:** Install multilib support: `sudo apt-get install gcc-multilib`
- **macOS/Others:** Install the `x86_64-elf-gcc` cross-compiler

### Error: Cannot find '-lgcc' or similar linking errors

Your cross-compiler isn't properly configured for bare-metal development. Use `x86_64-elf-gcc` built with `--without-headers` as shown in the build-from-source instructions.

### System GCC vs Cross-Compiler: Which Should I Use?

| Feature | System GCC | x86_64-elf-gcc |
|---------|-----------|----------------|
| Ease of installation | ✅ Easy (package manager) | ⚠️ Requires building or Homebrew |
| 32-bit + 64-bit support | ⚠️ May need multilib | ✅ Built-in |
| Bare-metal targeting | ⚠️ May have issues | ✅ Designed for it |
| Consistency across platforms | ❌ Varies | ✅ Consistent |

**Recommendation:** Use `x86_64-elf-gcc` for best results and consistency.

## Custom Cross-Compiler Configuration

If you built your cross-compiler with different options, you may need to adjust the build flags. The compiler flags are defined in magefile.go:254-265.

### Using a Custom Prefix

```bash
export TOOLPREFIX="your-custom-prefix-"
mage multiboot
```

### Advanced: Modifying Build Flags

If you need to adjust compiler flags, edit `magefile.go` in the `initCflags()` function. For example, to add additional include paths:

```go
func initCflags() []string {
    cflags := strings.Fields("-fno-pic -static -fno-builtin -fno-strict-aliasing -O2 -Wall -Werror -fno-omit-frame-pointer -I. -nostdinc -I/path/to/includes")
    // ...
}
```

## References

- [OSDev Wiki: GCC Cross-Compiler](https://wiki.osdev.org/GCC_Cross-Compiler)
- [OSDev Wiki: Bare Bones](https://wiki.osdev.org/Bare_Bones)
- [Multiboot Specification](https://www.gnu.org/software/grub/manual/multiboot/multiboot.html)
- [eggos magefile.go](../magefile.go) - Build system implementation

## See Also

- [FAQ.md](../FAQ.md) - Frequently asked questions about eggos
- [docs/usage.md](./usage.md) - Command line usage
- [docs/internal.md](./internal.md) - Design internals
