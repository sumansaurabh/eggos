package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Printf("Program name: %s\n", os.Args[0])
	fmt.Printf("Number of arguments: %d\n", len(os.Args)-1)
	fmt.Printf("All arguments: %v\n", os.Args)
	
	if len(os.Args) > 1 {
		fmt.Println("\nArguments received:")
		for i, arg := range os.Args[1:] {
			fmt.Printf("  Argument %d: %s\n", i+1, arg)
		}
	} else {
		fmt.Println("\nNo arguments provided.")
		fmt.Println("Usage: egg run kernel.elf -a \"arg1 arg2 arg3\"")
	}
}
