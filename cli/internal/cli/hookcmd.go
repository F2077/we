package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/hook"
	"github.com/F2077/we/cli/internal/render"
)

var hookNames = []string{
	"plan-exit",
	"record-plan-approval",
	"next-prompt",
	"approval-guard",
	"session-start",
	"activity",
}

func newHookCommand(ctx *Context) *cobra.Command {
	hookCmd := &cobra.Command{
		Use:    "hook",
		Short:  "plugin hook helpers",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return errs.Usage("run we --help", "the following arguments are required: hook name")
		},
	}
	for _, name := range hookNames {
		name := name
		sub := &cobra.Command{
			Use:    name,
			Hidden: true,
			Args:   cobra.ArbitraryArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				ctx.Start("hook " + name)
				ctx.RawHandled = true
				raw, _ := io.ReadAll(ctx.In)
				event := ""
				if name == "activity" && len(args) > 0 {
					event = args[0]
				}
				out := ctx.Hook.Run(name, event, raw)
				switch v := out.Stdout.(type) {
				case hook.RawText:
					fmt.Fprint(cmd.OutOrStdout(), string(v))
				case nil:
				default:
					render.WriteJSON(cmd.OutOrStdout(), v)
				}
				if out.Stderr != "" {
					fmt.Fprintln(cmd.ErrOrStderr(), out.Stderr)
				}
				ctx.RawExit = out.ExitCode
				return nil
			},
		}
		hookCmd.AddCommand(sub)
	}
	return hookCmd
}
