// Command app is de FosyxInstaller-commandline.
package main

import (
	"os"

	"fosyxinstaller/features/cli"
)

var version = "0.1.0-dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr, version))
}
