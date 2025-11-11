<h1 align="center">
    <img src="./assets/files/eggos.png" />
</h1>

![CI](https://github.com/icexin/eggos/workflows/CI/badge.svg)

[English](README.md) | [中文说明](README_CN.md) | [हिंदी](README_HI.md)

Un unikernel de Go ejecutándose en hardware x86 bare metal

Ejecuta aplicaciones Go en hardware x86 bare metal, escrito completamente en Go (solo una pequeña cantidad de C y algo de ensamblador), soporta la mayoría de las características de Go (como GC, goroutine) y bibliotecas estándar, también viene con una pila de red que puede ejecutar la mayoría de las bibliotecas basadas en `net`.

El kernel completo es una aplicación go ejecutándose en ring0. No hay procesos ni primitivas de sincronización de procesos, solo goroutines y canales. No hay cargador elf, pero hay un intérprete de Javascript que puede ejecutar archivos de script js, y se agregará un intérprete WASM para ejecutar archivos WASM más adelante.

# Antecedentes

El runtime de Go proporciona algunas abstracciones básicas del sistema operativo. Goroutine corresponde a procesos y channel corresponde a comunicación entre procesos. Además, go tiene su propia gestión de memoria virtual, por lo que nació la idea de ejecutar programas Go en hardware bare metal.

Resulta que Go tiene la capacidad de manipular recursos de hardware, gracias al diseño de memoria controlable de Go, la capacidad de traducir directamente instrucciones de hardware sin una máquina virtual, y sintaxis similar a C. Todo esto hace posible que Go escriba programas que se ejecuten en hardware bare metal.
Sin embargo, también hay algunos desafíos. Go apila muchas instrucciones para realizar la programación de corrutinas y el GC de memoria, lo que trae algunos problemas en algunos lugares que no pueden ser reentrantes, como el manejo de interrupciones y las llamadas al sistema.

En general, escribir un kernel en Go es una experiencia muy interesante. Por un lado, me dio una comprensión profunda del runtime de Go. Por otro lado, también proporcionó un intento de escribir el kernel del sistema operativo en hardware bare metal además del lenguaje C.

# Arquitectura

<img src="https://i.imgur.com/gnq4m9h.png" width="700" />

# Capturas

![js](https://i.imgur.com/Canhd8D.gif)
![nes](https://i.imgur.com/WugXcTk.gif)
![gui](https://i.imgur.com/jILuMMk.png)



# Lista de características

- Características básicas de Go, como GC, goroutine, channel.
- Una consola simple que soporta edición básica de líneas.
- La pila de red soporta tcp/udp.
- Abstracción vfs al estilo Go usando [afero](https://github.com/spf13/afero)
- Un emulador de juegos nes usando [nes](https://github.com/fogleman/nes)
- Un intérprete de Javascript usando [otto](https://github.com/robertkrimen/otto)
- Frame buffer basado en VBE.
- Algunas aplicaciones de red simples (httpd, sshd).
- Soporte GUI por [nucular](https://github.com/aarzilli/nucular).


# Dependencias

- Go 1.16.x (versiones superiores pueden no funcionar)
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

# Inicio rápido

``` bash
$ mage qemu
```

# Construye tu propio unikernel

eggos tiene la capacidad de convertir un programa go normal en un `ELF unikernel` que puede ejecutarse en hardware bare metal.

Primero, obtén el binario `egg`, al que se puede acceder a través de https://github.com/icexin/eggos/releases, o directamente a través de `go install github.com/icexin/eggos/cmd/egg`

Ejecuta `egg build -o kernel.elf` en el directorio de tu proyecto para obtener el archivo del kernel, y luego ejecuta `egg run kernel.elf` para iniciar la máquina virtual qemu para ejecutar el kernel.

`egg pack -o eggos.iso -k kernel.elf` puede empaquetar el kernel en un archivo iso, y luego puedes usar https://github.com/ventoy/Ventoy para ejecutar el archivo iso en hardware bare metal.

Aquí hay algunos ejemplos [ejemplos](./app/examples)

¡Happy hacking!

# Depuración

Puedes usar directamente el comando gdb para depurar, o usar vscode para depuración gráfica.

Primero necesitas instalar gdb, si estás en macos, ejecuta el siguiente comando

``` bash
brew install x86_64-elf-gdb
```

Usa la extensión `Native Debug` en vscode para soportar la depuración con gdb

Primero ejecuta el comando `mage qemudebug` para que qemu inicie el servidor gdb, y luego usa la función de depuración de vscode para iniciar una sesión de depuración. El archivo de configuración de depuración de vscode está integrado en el proyecto.

Go proporciona soporte simple para gdb, consulta [Debugging Go Code with GDB](https://golang.org/doc/gdb) para más detalles

![vscode-gdb](https://i.imgur.com/KIg6l5A.png)

# Ejecutando en hardware bare metal

Si quieres que eggos se ejecute en hardware bare metal, se recomienda usar grub como bootloader.

El multiboot.elf generado después de ejecutar el comando make es una imagen del kernel que cumple con la especificación multiboot, que puede ser reconocida directamente por grub y arrancada en hardware bare metal. El archivo de configuración de ejemplo se refiere a `boot/grub.cfg`

# Documentación

[docs/README.md](docs/README.md)

# Hoja de ruta

- [ ] WASM runner
- [x] Soporte GUI
- [x] Gráficos 3D
- [x] Soporte x86_64
- [ ] Soporte SMP
- [ ] Soporte de servidor en la nube (virtio)
- [ ] Soporte Raspberry Pi (arm64 también conocido como aarch64)

# Bugs

El programa todavía tiene muchos bugs, a menudo pierde respuesta o entra en panic. Si estás dispuesto a contribuir, por favor envía un PR, ¡gracias!

# Agradecimientos especiales

El nacimiento de mi pequeña hija trajo mucha alegría a la familia. Este proyecto fue nombrado en honor a su nombre `Xiao Dandan`. Mi esposa y mi madre también me dieron mucho apoyo y me permitieron trabajar en este proyecto en mi tiempo libre. :heart: :heart: :heart:
