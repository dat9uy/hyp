// Command hyp is the hyp v3 kernel.
package main

import (
	"os"

	"github.com/dat9uy/hyp/internal/kernel"
)

func main() {
	os.Exit(kernel.FromOS().Main(os.Args[1:]))
}
