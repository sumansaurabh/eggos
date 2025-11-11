package tests

import (
	"os"
	"testing"
)

func TestEnv(t *testing.T) {
	for _, env := range os.Environ() {
		t.Log(env)
	}
}

func TestArgs(t *testing.T) {
	t.Logf("Program name: %s", os.Args[0])
	t.Logf("Number of arguments: %d", len(os.Args)-1)
	t.Logf("All arguments: %v", os.Args)
	
	// os.Args should at least contain the program name
	if len(os.Args) < 1 {
		t.Fatal("os.Args should contain at least the program name")
	}
	
	// First argument should be the program name
	if os.Args[0] == "" {
		t.Error("os.Args[0] (program name) should not be empty")
	}
	
	// Log each argument
	for i, arg := range os.Args {
		t.Logf("  os.Args[%d] = %q", i, arg)
	}
}
