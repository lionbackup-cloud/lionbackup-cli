package document

import (
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/document/download"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd/partner/document/list"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
)

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "document",
		Short: "Lists and downloads partner documents",
		Long: fmt.Sprintf("%s\n%s",
			"Provides functionality for the documents of the partner program: the partner agreement and data processing agreements, and per customer the processing chain, the confidentiality undertaking and the evidence.",
			"Every PDF is built anew from the current data on download, and every download is recorded in the audit log.",
		),
		Args: args.NoArgs,
		Run:  utils.CmdHelp,
	}
	addSubcommands(cmd, params)

	return cmd
}

func addSubcommands(cmd *cobra.Command, params *types.CmdParams) {
	cmd.AddCommand(list.NewCmd(params))
	cmd.AddCommand(download.NewCmd(params))
}
