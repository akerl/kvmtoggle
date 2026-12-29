// kvmtoggle runs a webserver to toggle KVMs using magic keycombos
package main

import (
	"fmt"
	"os"

	"github.com/akerl/kvmtoggle/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
