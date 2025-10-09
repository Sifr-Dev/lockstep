// lockstep prototype entry point (the task CLI).
// prototype entry point for lockstep
package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {