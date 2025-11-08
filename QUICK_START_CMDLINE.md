# Quick Start: Command Line Arguments

## TL;DR

Pass arguments to your eggos kernel using the `-a` flag:

```bash
egg run kernel.elf -a "your arguments here"
```

Access them in your Go code:

```go
import "os"

func main() {
    for i, arg := range os.Args {
        println(i, arg)
    }
}
```

## Quick Examples

### Example 1: Debug Mode
```bash
egg run kernel.elf -a "debug"
```

```go
// In your kernel code
if len(os.Args) > 1 && os.Args[1] == "debug" {
    log.SetLevel(log.DebugLevel)
}
```

### Example 2: Configuration
```bash
egg run kernel.elf -a "mode=test timeout=30 verbose"
```

```go
// In your kernel code
config := parseArgs(os.Args[1:])
// config["mode"] = "test"
// config["timeout"] = "30"
```

### Example 3: Multiple Values
```bash
egg run kernel.elf -a "server1 server2 server3"
```

```go
// In your kernel code
servers := os.Args[1:] // ["server1", "server2", "server3"]
```

## Try the Example

```bash
cd app/examples/cmdline
egg run -a "hello world foo=bar test=123"
```

## Alternative Methods

### Using QEMU_OPTS
```bash
export QEMU_OPTS="-append 'arg1 arg2'"
egg run kernel.elf
```

### Using mage
```bash
QEMU_OPTS="-append 'debug mode=test'" mage qemu
```

## Notes

- Arguments are space-separated
- `os.Args[0]` is always "eggos"
- Your arguments start at `os.Args[1]`
- No arguments? `os.Args` = `["eggos"]`

## Need Help?

See `CMDLINE_ARGS.md` for detailed documentation.
