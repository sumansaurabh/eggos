<h1 align="center">
    <img src="./assets/files/eggos.png" />
</h1>

![CI](https://github.com/icexin/eggos/workflows/CI/badge.svg)

[English](README.md) | [简体中文](README_CN.md) | [हिंदी](README_HI.md) | [Español](README_ES.md)

一個運行在 x86 裸機上的 Go unikernel

在 x86 裸機上運行 Go 應用程序，完全用 Go 編寫（只有少量的 C 和一些組合語言），支持 Go 的大多數功能（如 GC、goroutine）和標準庫，還附帶一個網絡堆棧，可以運行大多數基於 `net` 的庫。

整個內核是一個運行在 ring0 上的 go 應用程序。沒有進程和進程同步原語，只有 goroutines 和 channels。沒有 elf 加載器，但有一個 Javascript 解釋器可以運行 js 腳本文件，稍後將添加一個 WASM 解釋器來運行 WASM 文件。

# 背景

Go 的運行時提供了一些基本的操作系統抽象。Goroutine 對應於進程，channel 對應於進程間通信。此外，go 有自己的虛擬內存管理，因此產生了在裸機上運行 Go 程序的想法。

事實證明，Go 有能力操作硬件資源，這要歸功於 Go 的可控內存佈局、無需虛擬機即可直接轉換硬件指令的能力以及類似 C 的語法。這些都使得 Go 可以編寫在裸機上運行的程序。
然而，也存在一些挑戰。Go 在許多指令中堆積以執行協程調度和內存 GC，這在一些不能重入的地方帶來了一些麻煩，例如中斷處理和系統調用。

總的來說，用 Go 編寫內核是一次非常有趣的經歷。一方面，它讓我深入了解了 Go 的運行時。另一方面，它也提供了除 C 語言之外在裸機上編寫操作系統內核的嘗試。

# 架構

<img src="https://i.imgur.com/gnq4m9h.png" width="700" />

# 快照

![js](https://i.imgur.com/Canhd8D.gif)
![nes](https://i.imgur.com/WugXcTk.gif)
![gui](https://i.imgur.com/jILuMMk.png)



# 功能列表

- 基本的 Go 功能，如 GC、goroutine、channel。
- 一個支持基本行編輯的簡單控制台。
- 網絡堆棧支持 tcp/udp。
- 使用 [afero](https://github.com/spf13/afero) 的 Go 風格 vfs 抽象
- 使用 [nes](https://github.com/fogleman/nes) 的 nes 遊戲模擬器
- 使用 [otto](https://github.com/robertkrimen/otto) 的 Javascript 解釋器
- 基於 VBE 的幀緩衝區。
- 一些簡單的網絡應用程序（httpd、sshd）。
- 通過 [nucular](https://github.com/aarzilli/nucular) 支持 GUI。


# 依賴項

- Go 1.16.x（更高版本可能無法工作）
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

# 快速開始

``` bash
$ mage qemu
```

# 構建自己的 unikernel

eggos 具有將普通 go 程序轉換為可在裸機上運行的 `ELF unikernel` 的能力。

首先，獲取 `egg` 二進制文件，可以通過 https://github.com/icexin/eggos/releases 訪問，或直接通過 `go install github.com/icexin/eggos/cmd/egg`

在您的項目目錄中運行 `egg build -o kernel.elf` 以獲取內核文件，然後運行 `egg run kernel.elf` 啟動 qemu 虛擬機來運行內核。

`egg pack -o eggos.iso -k kernel.elf` 可以將內核打包成 iso 文件，然後您可以使用 https://github.com/ventoy/Ventoy 在裸機上運行 iso 文件。

這裡有一些示例 [示例](./app/examples)

Happy hacking!

# 調試

您可以直接使用 gdb 命令進行調試，或使用 vscode 進行圖形化調試。

首先您需要安裝 gdb，如果您在 macos 下，執行以下命令

``` bash
brew install x86_64-elf-gdb
```

在 vscode 中使用 `Native Debug` 擴展來支持使用 gdb 進行調試

首先執行 `mage qemudebug` 命令讓 qemu 啟動 gdb 服務器，然後使用 vscode 的調試功能啟動調試會話。vscode 的調試配置文件內置在項目中。

Go 為 gdb 提供了簡單的支持，詳見 [Debugging Go Code with GDB](https://golang.org/doc/gdb)

![vscode-gdb](https://i.imgur.com/KIg6l5A.png)

# 在裸機上運行

如果您希望 eggos 在裸機上運行，建議使用 grub 作為引導加載程序。

執行 make 命令後生成的 multiboot.elf 是符合 multiboot 規範的內核映像，可以直接被 grub 識別並在裸機上引導。示例配置文件參考 `boot/grub.cfg`

# 文檔

[docs/README.md](docs/README.md)

# 路線圖

- [ ] WASM runner
- [x] GUI 支持
- [x] 3D 圖形
- [x] x86_64 支持
- [ ] SMP 支持
- [ ] 雲服務器支持（virtio）
- [ ] Raspberry Pi 支持（arm64 又名 aarch64）

# Bug

該程序仍然有很多 bug，經常失去響應或 panic。如果您願意貢獻，請提交 PR，謝謝！

# 特別感謝

我小女兒的出生給家庭帶來了很多歡樂。這個項目以她的名字 `Xiao Dandan` 命名。我的妻子和母親也給了我很多支持，讓我在業餘時間從事這個項目。:heart: :heart: :heart:
