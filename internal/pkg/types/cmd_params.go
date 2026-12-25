package types

import (
	"io/fs"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
)

type CmdParams struct {
	Printer    *print.Printer
	CliVersion string
	Date       string
	Fs         fs.FS
	Args       []string
}
