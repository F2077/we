package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
)

var rootCommands = []string{
	"init", "status", "approve", "plan-file", "activity", "build", "review",
	"done", "drop", "settings", "statusline", "tasklist", "allow",
}

func addFullFlag(ctx *Context, cmd *cobra.Command) {
	cmd.PersistentFlags().BoolVar(&ctx.Full, "full", false,
		"print the whole output; the default bounds it and says how much was cut")
}

func NewRoot(ctx *Context) *cobra.Command {
	var showVersion bool
	root := &cobra.Command{
		Use:           "we",
		Short:         "Lightweight plan and build workflow.",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if showVersion {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "we %s\n", ctx.Version)
				return nil
			}
			if len(args) > 0 {
				return invalidCommand(args[0], rootCommands)
			}
			return errs.Usage("run we --help", "the following arguments are required: command")
		},
	}
	root.Flags().BoolVar(&showVersion, "version", false, "show program's version number and exit")
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().BoolVar(&ctx.JSON, "json", false,
		"emit a machine-readable JSON result instead of prose")
	root.SetHelpCommand(&cobra.Command{
		Use:    "we-help [command]",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errs.New("UsageError", errs.ExitUsage, "run we --help", "invalid arguments")
		},
	})
	root.AddCommand(
		newInitCommand(ctx),
		newStatusCommand(ctx),
		newApproveCommand(ctx),
		newPlanFileCommand(ctx),
		newActivityCommand(ctx),
		newBuildCommand(ctx),
		newReviewCommand(ctx),
		newDoneCommand(ctx),
		newDropCommand(ctx),
		newSettingsCommand(ctx),
		newStatuslineCommand(ctx),
		newTasklistCommand(ctx),
		newAllowCommand(ctx),
		newHookCommand(ctx),
	)
	return root
}
