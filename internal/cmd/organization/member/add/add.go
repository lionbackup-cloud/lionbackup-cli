package add

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/args"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/errors"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/examples"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/flags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/globalflags"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/client"
	lbUtils "git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/services/lionbackup/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

const (
	organizationIdFlag = "organization-id"
	emailFlag          = "email"
	roleFlag           = "role"
)

// roles a new member can be given right away; without --role they stay
// "member".
var roles = []string{"owner", "admin", "writer", "reader", "billing", "auditor", "network"}

type inputModel struct {
	*globalflags.GlobalFlagModel
	OrganizationId string
	Email          string
	Role           *string
}

// memberAPI is the part of *sdk.Client the command uses.
type memberAPI interface {
	InviteMember(ctx context.Context, orgID, email string) (*sdk.Member, error)
	UpdateMember(ctx context.Context, orgID string, userID int64, role string) (*sdk.Member, error)
	RemoveMember(ctx context.Context, orgID string, userID int64) error
}

func NewCmd(params *types.CmdParams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Adds a member to an organization",
		Long: fmt.Sprintf("%s\n%s\n%s",
			`Adds a registered lionbackup user to an organization. The user joins as "member", which grants nothing until a permission group or another organization role does; there is no invitation e-mail.`,
			"With --role the role is set right after the invitation; only an organization owner may set roles. If setting the role fails, the user is removed from the organization again.",
			"Organization owners and admins may add members.",
		),
		Args: args.NoArgs,
		Example: examples.Build(
			examples.NewExample(
				`Add the user anna@example.com to the organization with ID xxx`,
				"$ lionbackup-cli organization member add --organization-id xxx --email anna@example.com"),
			examples.NewExample(
				`Add the user anna@example.com to the organization with ID xxx as admin`,
				"$ lionbackup-cli organization member add --organization-id xxx --email anna@example.com --role admin"),
		),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()

			model, err := parseInput(params.Printer, cmd, args)
			if err != nil {
				return err
			}

			// Configure API client
			apiClient, err := client.ConfigureClient(params.Printer, params.CliVersion)
			if err != nil {
				return err
			}

			prompt := fmt.Sprintf("Are you sure you want to add %q to the organization with ID %q?", model.Email, model.OrganizationId)
			if model.Role != nil {
				prompt = fmt.Sprintf("Are you sure you want to add %q to the organization with ID %q as %s?", model.Email, model.OrganizationId, *model.Role)
			}

			err = params.Printer.PromptForConfirmation(prompt)
			if err != nil {
				return err
			}

			// Call API
			member, err := addMember(ctx, params.Printer, apiClient, model)
			if err != nil {
				return err
			}

			return outputResult(params.Printer, model, member)
		},
	}
	configureFlags(cmd)

	return cmd
}

func configureFlags(cmd *cobra.Command) {
	cmd.Flags().Var(flags.UUIDFlag(), organizationIdFlag, "Organization ID")
	cmd.Flags().Var(flags.EmailFlag(), emailFlag, "E-mail address of the registered lionbackup user")
	flags.StringEnumFlag(roleFlag, roles, `Organization role to set right away. If unset, the user stays "member"`).Register(cmd.Flags())

	err := flags.MarkFlagsRequired(cmd, organizationIdFlag, emailFlag)
	cobra.CheckErr(err)
}

func parseInput(p *print.Printer, cmd *cobra.Command, _ []string) (*inputModel, error) {
	globalFlags := globalflags.Parse(p, cmd)

	model := inputModel{
		GlobalFlagModel: globalFlags,
		OrganizationId:  flags.FlagToStringValue(p, cmd, organizationIdFlag),
		Email:           flags.FlagToStringValue(p, cmd, emailFlag),
		Role:            flags.FlagToStringPointer(p, cmd, roleFlag),
	}

	p.DebugInputModel(model)

	return &model, nil
}

// addMember invites the user and, with a role, sets it, as the Terraform
// provider does. A user whose role cannot be set is removed again, so that a
// failed command leaves no member behind.
func addMember(ctx context.Context, p *print.Printer, apiClient memberAPI, model *inputModel) (*sdk.Member, error) {
	member, err := apiClient.InviteMember(ctx, model.OrganizationId, model.Email)
	if err != nil {
		return nil, errors.NewRequestFailedError(err)
	}

	if member == nil {
		return nil, fmt.Errorf("the API answered the invitation without the member")
	}

	if model.Role == nil {
		return member, nil
	}

	updated, err := apiClient.UpdateMember(ctx, model.OrganizationId, member.ID, *model.Role)
	if err == nil && updated == nil {
		err = fmt.Errorf("the API answered the role change without the member")
	}

	if err != nil {
		removeErr := apiClient.RemoveMember(ctx, model.OrganizationId, member.ID)
		if removeErr != nil {
			p.Warn("The role could not be set, and removing the user with ID %d from the organization again failed as well: %v\nRemove them with:\n  $ lionbackup-cli organization member remove %d --organization-id %s\n",
				member.ID, errors.NewRequestFailedError(removeErr), member.ID, model.OrganizationId)
		} else {
			p.Info("The role could not be set, so the user was removed from the organization again\n")
		}

		return nil, errors.NewRequestFailedError(err)
	}

	return updated, nil
}

func outputResult(p *print.Printer, model *inputModel, member *sdk.Member) error {
	if member == nil {
		return fmt.Errorf("response is empty")
	}

	if model.GlobalFlagModel == nil {
		return fmt.Errorf("globalflags are empty")
	}

	return p.OutputResult(model.OutputFormat, member, func() error {
		p.Outputf("Added %q to the organization with ID %q as %s. User ID: %d\n",
			lbUtils.PtrString(member.Email, model.Email), model.OrganizationId, member.Role, member.ID)
		return nil
	})
}
