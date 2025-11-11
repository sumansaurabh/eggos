<h1 align="center">
    <img src="./assets/files/eggos.png" />
</h1>

![CI](https://github.com/icexin/eggos/workflows/CI/badge.svg)

[English](README.md) | [हिंदी](README_HI.md) | [Español](README_ES.md)

在 x86 裸机上运行的 Go unikernel

在 x86 裸机上运行 Go 应用程序，完全使用 Go 编写（只有少量 C 和一些汇编），支持 Go 的大多数功能（如 GC、goroutine）和标准库，还附带一个网络栈，可以运行大多数基于 `net` 的库。

整个内核是一个运行在 ring0 上的 go 应用程序。没有进程和进程同步原语，只有 goroutines 和 channels。没有 elf 加载器，但有一个可以运行 js 脚本文件的 Javascript 解释器，稍后将添加一个 WASM 解释器来运行 WASM 文件。

# 背景

Go 的 runtime 提供了一些基本的操作系统抽象。Goroutine 对应进程，channel 对应进程间通信。此外，go 有自己的虚拟内存管理，因此产生了在裸机上运行 Go 程序的想法。

事实证明，Go 具有操控硬件资源的能力，这要归功于 Go 可控的内存布局、无需虚拟机即可直接翻译硬件指令的能力以及类 C 语法。这些都使得 Go 能够编写在裸机上运行的程序成为可能。
然而，也存在一些挑战。Go 在许多指令中打桩以执行协程调度和内存 GC，这在某些不能重入的地方带来了一些麻烦，例如中断处理和系统调用。

总的来说，用 Go 编写内核是一次非常有趣的体验。一方面，它让我深入理解了 Go 的 runtime。另一方面，它也提供了除 C 语言之外在裸机上编写操作系统内核的尝试。

# 架构

<img src="https://i.imgur.com/gnq4m9h.png" width="700" />

# 快照

![js](https://i.imgur.com/Canhd8D.gif)
![nes](https://i.imgur.com/WugXcTk.gif)
![gui](https://i.imgur.com/jILuMMk.png)



# 功能列表

- 基本的 Go 功能，如 GC、goroutine、channel。
- 一个支持基本行编辑的简单控制台。
- 网络栈支持 tcp/udp。
- 使用 [afero](https://github.com/spf13/afero) 的 Go 风格 vfs 抽象
- 使用 [nes](https://github.com/fogleman/nes) 的 NES 游戏模拟器
- 使用 [otto](https://github.com/robertkrimen/otto) 的 Javascript 解释器
- 基于 VBE 的帧缓冲区。
- 一些简单的网络应用程序（httpd、sshd）。
- 通过 [nucular](https://github.com/aarzilli/nucular) 支持 GUI。


# 依赖项

- Go 1.16.x（更高版本可能无法工作）
- gcc
- qemu
- mage

## MacOS

``` bash
$ go get github.com/magefile/mage
$ brew install x86_64-elf-binutils x86_64-elf-gcc x86_64-elf-gdb
$ brew install qemu
```

## Ubuntu

``` bash
$ go get github.com/magefile/mage
$ sudo apt-get install build-essential qemu
```

# 快速开始

``` bash
$ mage qemu
```

# 构建你自己的 unikernel

eggos 具有将普通 go 程序转换为可以在裸机上运行的 `ELF unikernel` 的能力。

首先，获取 `egg` 二进制文件，可以通过 https://github.com/icexin/eggos/releases 访问，或直接通过 `go install github.com/icexin/eggos/cmd/egg`

在你的项目目录中运行 `egg build -o kernel.elf` 以获取内核文件，然后运行 `egg run kernel.elf` 启动 qemu 虚拟机以运行内核。

`egg pack -o eggos.iso -k kernel.elf` 可以将内核打包成一个 iso 文件，然后你可以使用 https://github.com/ventoy/Ventoy 在裸机上运行 iso 文件。

这里有一些示例 [examples](./app/examples)

Happy hacking!

# 调试

你可以直接使用 gdb 命令进行调试，或使用 vscode 进行图形化调试。

首先你需要安装 gdb，如果你在 macos 下，执行以下命令

``` bash
brew install x86_64-elf-gdb
```

在 vscode 中使用扩展 `Native Debug` 以支持使用 gdb 进行调试

首先执行 `mage qemudebug` 命令让 qemu 启动 gdb 服务器，然后使用 vscode 的调试功能启动调试会话。vscode 的调试配置文件内置在项目中。

Go 为 gdb 提供了简单的支持，详见 [Debugging Go Code with GDB](https://golang.org/doc/gdb)

![vscode-gdb](https://i.imgur.com/KIg6l5A.png)

# 在裸机上运行

如果你想让 eggos 在裸机上运行，建议使用 grub 作为引导加载程序。

执行 make 命令后生成的 multiboot.elf 是一个符合 multiboot 规范的内核镜像，可以直接被 grub 识别并在裸机上引导。示例配置文件参考 `boot/grub.cfg`

# 文档

[docs/README.md](docs/README.md)

# 路线图

- [ ] WASM runner
- [x] GUI support
- [x] 3D graphic
- [x] x86_64 support
- [ ] SMP support
- [ ] Cloud server support (virtio)
- [ ] Raspberry Pi support (arm64 aka aarch64)

# 错误

程序仍然有很多错误，经常失去响应或 panic。如果你愿意贡献，请提交 PR，谢谢！

# 特别感谢

我的小女儿的出生给家庭带来了很多欢乐。这个项目以她的名字 `Xiao Dandan` 命名。我的妻子和母亲也给了我很多支持，让我在业余时间从事这个项目。:heart: :heart: :heart:
