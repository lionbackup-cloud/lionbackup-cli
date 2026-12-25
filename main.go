package main

import (
	"os"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/config"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

// These values are overwritten by GoReleaser at build time
var (
	version = "DEV"
	date    = "UNKNOWN"
)

func main() {
	// Set up configuration files
	config.InitConfig()

	printer := print.NewPrinter(
		os.Stdin,
		os.Stdout,
		os.Stderr,
	)

	params := types.CmdParams{
		Printer:    printer,
		CliVersion: version,
		Date:       date,
		Fs:         utils.OsFS{},
		Args:       os.Args[1:],
	}
	if !cmd.Execute(&params) {
		os.Exit(1)
	}
}
