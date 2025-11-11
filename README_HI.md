<h1 align="center">
    <img src="./assets/files/eggos.png" />
</h1>

![CI](https://github.com/icexin/eggos/workflows/CI/badge.svg)

[English](README.md) | [中文说明](README_CN.md) | [Español](README_ES.md)

x86 बेयर मेटल पर चलने वाला Go unikernel

x86 बेयर मेटल पर Go एप्लिकेशन चलाएं, पूरी तरह से Go में लिखा गया (केवल थोड़ी मात्रा में C और कुछ असेंबली), Go की अधिकांश विशेषताओं (जैसे GC, goroutine) और मानक लाइब्रेरीज़ का समर्थन करता है, साथ ही एक नेटवर्क स्टैक के साथ आता है जो अधिकांश `net` आधारित लाइब्रेरीज़ को चला सकता है।

संपूर्ण कर्नेल एक go एप्लिकेशन है जो ring0 पर चल रहा है। कोई प्रोसेस और प्रोसेस सिंक्रनाइज़ेशन प्रिमिटिव नहीं हैं, केवल goroutines और channels हैं। कोई elf loader नहीं है, लेकिन एक Javascript इंटरप्रेटर है जो js स्क्रिप्ट फ़ाइलें चला सकता है, और बाद में WASM फ़ाइलें चलाने के लिए एक WASM इंटरप्रेटर जोड़ा जाएगा।

# पृष्ठभूमि

Go का runtime कुछ बुनियादी ऑपरेटिंग सिस्टम अब्स्ट्रैक्शन प्रदान करता है। Goroutine प्रोसेस के अनुरूप है और channel इंटर-प्रोसेस कम्युनिकेशन के अनुरूप है। इसके अलावा, go का अपना वर्चुअल मेमोरी मैनेजमेंट है, इसलिए बेयर मेटल पर Go प्रोग्राम चलाने का विचार पैदा हुआ।

यह पता चला कि Go में हार्डवेयर संसाधनों को मैनिपुलेट करने की क्षमता है, Go के नियंत्रणीय मेमोरी लेआउट, वर्चुअल मशीन के बिना हार्डवेयर निर्देशों का सीधे अनुवाद करने की क्षमता और C जैसे सिंटैक्स के लिए धन्यवाद। ये सभी Go के लिए बेयर मेटल पर चलने वाले प्रोग्राम लिखना संभव बनाते हैं।
हालांकि, कुछ चुनौतियां भी हैं। Go coroutine शेड्यूलिंग और मेमोरी GC करने के लिए कई निर्देशों में पाइलिंग करता है, जो कुछ जगहों पर परेशानी लाता है जो reentrant नहीं हो सकते, जैसे इंटरप्ट हैंडलिंग और सिस्टम कॉल।

सामान्य तौर पर, Go में कर्नेल लिखना एक बहुत ही रोचक अनुभव है। एक ओर, इसने मुझे Go के runtime की गहरी समझ दी। दूसरी ओर, इसने C भाषा के अलावा बेयर मेटल पर ऑपरेटिंग सिस्टम कर्नेल लिखने का एक प्रयास भी प्रदान किया।

# आर्किटेक्चर

<img src="https://i.imgur.com/gnq4m9h.png" width="700" />

# स्नैपशॉट

![js](https://i.imgur.com/Canhd8D.gif)
![nes](https://i.imgur.com/WugXcTk.gif)
![gui](https://i.imgur.com/jILuMMk.png)



# फीचर सूची

- बुनियादी Go फीचर्स, जैसे GC, goroutine, channel।
- एक सरल कंसोल जो बुनियादी लाइन एडिटिंग का समर्थन करता है।
- नेटवर्क स्टैक tcp/udp का समर्थन करता है।
- [afero](https://github.com/spf13/afero) का उपयोग करके Go स्टाइल vfs अब्स्ट्रैक्शन
- [nes](https://github.com/fogleman/nes) का उपयोग करके NES गेम एमुलेटर
- [otto](https://github.com/robertkrimen/otto) का उपयोग करके Javascript इंटरप्रेटर
- VBE आधारित फ्रेम बफर।
- कुछ सरल नेटवर्क ऐप्स (httpd, sshd)।
- [nucular](https://github.com/aarzilli/nucular) द्वारा GUI समर्थन।


# निर्भरताएं

- Go 1.16.x (उच्च संस्करण काम नहीं कर सकते)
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

# त्वरित प्रारंभ

``` bash
$ mage qemu
```

# अपना खुद का unikernel बनाएं

eggos में सामान्य go प्रोग्राम को `ELF unikernel` में बदलने की क्षमता है जो बेयर मेटल पर चल सकता है।

सबसे पहले, `egg` बाइनरी प्राप्त करें, जिसे https://github.com/icexin/eggos/releases के माध्यम से एक्सेस किया जा सकता है, या सीधे `go install github.com/icexin/eggos/cmd/egg` के माध्यम से

कर्नेल फ़ाइल प्राप्त करने के लिए अपनी प्रोजेक्ट डायरेक्टरी में `egg build -o kernel.elf` चलाएं, और फिर कर्नेल को चलाने के लिए qemu वर्चुअल मशीन शुरू करने के लिए `egg run kernel.elf` चलाएं।

`egg pack -o eggos.iso -k kernel.elf` कर्नेल को एक iso फ़ाइल में पैक कर सकता है, और फिर आप बेयर मेटल पर iso फ़ाइल चलाने के लिए https://github.com/ventoy/Ventoy का उपयोग कर सकते हैं।

यहाँ कुछ उदाहरण हैं [examples](./app/examples)

Happy hacking!

# डीबग

आप सीधे gdb कमांड का उपयोग करके डीबग कर सकते हैं, या ग्राफिकल डीबगिंग के लिए vscode का उपयोग कर सकते हैं।

सबसे पहले आपको gdb इंस्टॉल करना होगा, यदि आप macos के तहत हैं, तो निम्न कमांड निष्पादित करें

``` bash
brew install x86_64-elf-gdb
```

gdb के साथ डीबगिंग का समर्थन करने के लिए vscode में एक्सटेंशन `Native Debug` का उपयोग करें

पहले `mage qemudebug` कमांड निष्पादित करें ताकि qemu gdb सर्वर शुरू करे, और फिर डीबग सेशन शुरू करने के लिए vscode की डीबग कार्यक्षमता का उपयोग करें। vscode की डीबग कॉन्फ़िगरेशन फ़ाइल प्रोजेक्ट में बिल्ट-इन है।

Go gdb के लिए सरल समर्थन प्रदान करता है, विवरण के लिए [Debugging Go Code with GDB](https://golang.org/doc/gdb) देखें

![vscode-gdb](https://i.imgur.com/KIg6l5A.png)

# बेयर मेटल पर चलाना

यदि आप चाहते हैं कि eggos बेयर मेटल पर चले, तो बूटलोडर के रूप में grub का उपयोग करने की सिफारिश की जाती है।

make कमांड निष्पादित करने के बाद उत्पन्न multiboot.elf एक कर्नेल इमेज है जो multiboot विशिष्टता के अनुरूप है, जिसे सीधे grub द्वारा पहचाना जा सकता है और बेयर मेटल पर बूट किया जा सकता है। नमूना कॉन्फ़िगरेशन फ़ाइल `boot/grub.cfg` को देखें

# प्रलेखन

[docs/README.md](docs/README.md)

# रोडमैप

- [ ] WASM runner
- [x] GUI support
- [x] 3D graphic
- [x] x86_64 support
- [ ] SMP support
- [ ] Cloud server support (virtio)
- [ ] Raspberry Pi support (arm64 aka aarch64)

# बग्स

प्रोग्राम में अभी भी बहुत सारे बग हैं, अक्सर प्रतिक्रिया खो देता है या panic होता है। यदि आप योगदान करने के इच्छुक हैं, तो कृपया एक PR सबमिट करें, धन्यवाद!

# विशेष धन्यवाद

मेरी छोटी बेटी के जन्म ने परिवार में बहुत खुशियाँ लाईं। इस प्रोजेक्ट का नाम उनके नाम `Xiao Dandan` के नाम पर रखा गया था। मेरी पत्नी और माँ ने भी मुझे बहुत समर्थन दिया और मुझे अपने खाली समय में इस प्रोजेक्ट पर काम करने दिया। :heart: :heart: :heart:
