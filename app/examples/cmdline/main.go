package main

import (
	"fmt"
	"os"
	"strings"

	_ "github.com/icexin/eggos"
	"github.com/icexin/eggos/app/sh"
	"github.com/icexin/eggos/console"
	"github.com/icexin/eggos/log"
)

func main() {
	log.Infof("[cmdline example] Starting command line arguments demo")
	log.Infof("[cmdline example] os.Args: %v", os.Args)
	log.Infof("[cmdline example] Number of arguments: %d", len(os.Args))

	w := console.Console()

	// Print all arguments
	fmt.Fprintf(w, "\n=== Command Line Arguments Demo ===\n")
	fmt.Fprintf(w, "Total arguments: %d\n\n", len(os.Args))

	for i, arg := range os.Args {
		fmt.Fprintf(w, "  Args[%d]: %s\n", i, arg)
	}

	// Parse key=value style arguments
	fmt.Fprintf(w, "\n=== Parsed Key-Value Arguments ===\n")
	for i, arg := range os.Args {
		if i == 0 {
			continue // Skip program name
		}
		if strings.Contains(arg, "=") {
			parts := strings.SplitN(arg, "=", 2)
			fmt.Fprintf(w, "  %s = %s\n", parts[0], parts[1])
		}
	}

	fmt.Fprintf(w, "\n=== Demo Complete ===\n")
	fmt.Fprintf(w, "\nStarting shell...\n\n")

	// Start the shell
	sh.Bootstrap()
}
