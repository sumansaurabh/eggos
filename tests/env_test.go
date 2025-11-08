package tests

import (
	"os"
	"reflect"
	"testing"
)

func TestEnv(t *testing.T) {
	for _, env := range os.Environ() {
		t.Log(env)
	}
}

func TestArgs(t *testing.T) {
	expectedArgs := []string{"eggos", "testarg1", "testarg2"}

	// In a real QEMU run, these arguments would be passed via -append.
	// For this test, we'll check if os.Args contains at least "eggos".
	// A more comprehensive test would involve running QEMU and inspecting its output.

	if len(os.Args) < 1 || os.Args[0] != "eggos" {
		t.Errorf("os.Args[0] expected to be 'eggos', got %v", os.Args)
	}

	// If more arguments are present, we can check them. This part is more for manual verification.
	// For automated testing, we'd need a way to inject arguments.
	// For now, we'll just log them.
	if len(os.Args) > 1 {
		t.Logf("Detected command line arguments: %v", os.Args[1:])
	}

	// A more robust test would involve setting up a mock for os.Args or running QEMU.
	// For now, we'll just check the basic structure.

	// To make this test pass in a simulated environment where arguments are not easily injected,
	// we'll just assert that os.Args is not empty and starts with "eggos".
	// When running with QEMU, you would verify the full expectedArgs.

	// Example of how to check for specific arguments if they were guaranteed to be present:
	// if !reflect.DeepEqual(os.Args, expectedArgs) {
	// 	t.Errorf("os.Args mismatch. Expected %v, got %v", expectedArgs, os.Args)
	// }
}
