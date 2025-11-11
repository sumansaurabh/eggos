<h1 align="center">
    <img src="./assets/files/eggos.png" />
</h1>

![CI](https://github.com/icexin/eggos/workflows/CI/badge.svg)

[English](README.md) | [简体中文](README_ZH.md) | [Español](README_ES.md)

एक Go unikernel जो x86 bare metal पर चलता है

x86 bare metal पर Go एप्लिकेशन चलाएं, पूरी तरह से Go में लिखा गया (केवल थोड़ी मात्रा में C और कुछ assembly), Go की अधिकांश सुविधाओं (जैसे GC, goroutine) और standard libraries का समर्थन करता है, साथ ही एक network stack के साथ आता है जो अधिकांश `net` आधारित libraries चला सकता है।

पूरा kernel ring0 पर चलने वाला एक go application है। कोई processes और process synchronization primitives नहीं हैं, केवल goroutines और channels हैं। कोई elf loader नहीं है, लेकिन एक Javascript interpreter है जो js script files चला सकता है, और WASM files चलाने के लिए बाद में एक WASM interpreter जोड़ा जाएगा।

# पृष्ठभूमि

Go का runtime कुछ बुनियादी operating system abstractions प्रदान करता है। Goroutine processes से संबंधित है और channel inter-process communication से। इसके अलावा, go का अपना virtual memory management है, इसलिए bare metal पर Go programs चलाने का विचार पैदा हुआ।

यह पता चला है कि Go में hardware resources को नियंत्रित करने की क्षमता है, Go के controllable memory layout, virtual machine के बिना सीधे hardware instructions का अनुवाद करने की क्षमता, और C-जैसे syntax के कारण। ये सभी Go के लिए bare metal पर चलने वाले programs लिखना संभव बनाते हैं।

हालांकि, कुछ चुनौतियां भी हैं। Go coroutine scheduling और memory GC करने के लिए कई instructions में piling करता है, जो कुछ स्थानों पर परेशानी लाता है जो reentrant नहीं हो सकते, जैसे interrupt handling और system calls।

सामान्य तौर पर, Go में kernel लिखना एक बहुत ही रोचक अनुभव है। एक ओर, इसने मुझे Go के runtime की गहरी समझ दी। दूसरी ओर, इसने C language के अलावा bare metal पर operating system kernel लिखने का एक प्रयास भी प्रदान किया।

# आर्किटेक्चर

<img src="https://i.imgur.com/gnq4m9h.png" width="700" />

# स्नैपशॉट

![js](https://i.imgur.com/Canhd8D.gif)
![nes](https://i.imgur.com/WugXcTk.gif)
![gui](https://i.imgur.com/jILuMMk.png)



# फीचर सूची

- बुनियादी Go सुविधाएं, जैसे GC, goroutine, channel
- एक सरल console जो बुनियादी line editing का समर्थन करता है
- Network stack tcp/udp का समर्थन करता है
- [afero](https://github.com/spf13/afero) का उपयोग करके Go style vfs abstraction
- [nes](https://github.com/fogleman/nes) का उपयोग करके एक nes game emulator
- [otto](https://github.com/robertkrimen/otto) का उपयोग करके एक Javascript interpreter
- VBE आधारित frame buffer
- कुछ सरल network apps (httpd, sshd)
- [nucular](https://github.com/aarzilli/nucular) द्वारा GUI समर्थन


# निर्भरताएँ

- Go 1.16.x (उच्च versions काम नहीं कर सकते)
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

# त्वरित शुरुआत

``` bash
$ mage qemu
```

# अपना खुद का unikernel बनाएं

eggos में सामान्य go program को एक `ELF unikernel` में बदलने की क्षमता है जो bare metal पर चल सकता है।

सबसे पहले, `egg` binary प्राप्त करें, जिसे https://github.com/icexin/eggos/releases के माध्यम से access किया जा सकता है, या सीधे `go install github.com/icexin/eggos/cmd/egg` के माध्यम से।

kernel file प्राप्त करने के लिए अपनी project directory में `egg build -o kernel.elf` चलाएं, और फिर kernel चलाने के लिए qemu virtual machine शुरू करने के लिए `egg run kernel.elf` चलाएं।

`egg pack -o eggos.iso -k kernel.elf` kernel को एक iso file में pack कर सकता है, और फिर आप bare metal पर iso file चलाने के लिए https://github.com/ventoy/Ventoy का उपयोग कर सकते हैं।

यहाँ कुछ उदाहरण हैं [उदाहरण](./app/examples)

Happy hacking!

# Debug

आप सीधे gdb command का उपयोग debug करने के लिए कर सकते हैं, या graphical debugging के लिए vscode का उपयोग कर सकते हैं।

सबसे पहले आपको gdb install करने की आवश्यकता है, यदि आप macos पर हैं, तो निम्नलिखित command execute करें

``` bash
brew install x86_64-elf-gdb
```

vscode में `Native Debug` extension का उपयोग gdb के साथ debugging का समर्थन करने के लिए करें

सबसे पहले `mage qemudebug` command execute करें ताकि qemu gdb server शुरू करे, और फिर debug session शुरू करने के लिए vscode के debug function का उपयोग करें। vscode की debug configuration file project में built-in है।

Go gdb के लिए सरल समर्थन प्रदान करता है, विवरण के लिए [Debugging Go Code with GDB](https://golang.org/doc/gdb) देखें

![vscode-gdb](https://i.imgur.com/KIg6l5A.png)

# Bare metal पर चलाना

यदि आप चाहते हैं कि eggos bare metal पर चले, तो bootloader के रूप में grub का उपयोग करने की सिफारिश की जाती है।

make command execute करने के बाद generated multiboot.elf एक kernel image है जो multiboot specification के अनुरूप है, जिसे सीधे grub द्वारा पहचाना जा सकता है और bare metal पर boot किया जा सकता है। sample configuration file के लिए `boot/grub.cfg` देखें

# दस्तावेज़ीकरण

[docs/README.md](docs/README.md)

# Roadmap

- [ ] WASM runner
- [x] GUI support
- [x] 3D graphic
- [x] x86_64 support
- [ ] SMP support
- [ ] Cloud server support (virtio)
- [ ] Raspberry Pi support (arm64 aka aarch64)

# Bugs

program में अभी भी बहुत सारे bugs हैं, अक्सर response खो देता है या panic करता है। यदि आप योगदान करने के इच्छुक हैं, तो कृपया एक PR submit करें, धन्यवाद!

# विशेष धन्यवाद

मेरी छोटी बेटी के जन्म ने परिवार में बहुत खुशी लाई। इस project का नाम उसके नाम `Xiao Dandan` के नाम पर रखा गया था। मेरी पत्नी और माँ ने भी मुझे बहुत समर्थन दिया और मुझे अपने खाली समय में इस project पर काम करने दिया। :heart: :heart: :heart:
