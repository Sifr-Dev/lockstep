// lockstep prototype entry point (the task CLI).
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("lockstep 0.1.0-proto")
		return
	}
	fmt.Println("lockstep: prototype ready")
}
