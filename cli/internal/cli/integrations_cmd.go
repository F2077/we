package cli

import (
	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
)

func newStatuslineCommand(ctx *Context) *cobra.Command {
	var install, uninstall, status, user bool
	cmd := &cobra.Command{
		Use:   "statusline",
		Short: "install, uninstall, query or render the status line",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("statusline")
			if install || uninstall {
				root := ctx.Root
				if user {
					root = ""
				}
				var lines []string
				var code int
				var err error
				if install {
					lines, code, err = ctx.Statusline.Install(root, user)
				} else {
					lines, code, err = ctx.Statusline.Uninstall(root, user)
				}
				if err != nil {
					return err
				}
				for _, line := range lines {
					ctx.Out.Say(line)
				}
				ctx.SetResult(code, nil)
				return nil
			}
			if status {
				lines, data := ctx.Statusline.Status(ctx.Root)
				for _, line := range lines {
					ctx.Out.Say(line)
				}
				ctx.SetResult(errs.ExitOK, data)
				return nil
			}
			payload := readStatuslinePayload(ctx)
			var sessionID *string
			if payload != nil {
				s := ""
				if v, ok := payload["session_id"].(string); ok {
					s = v
				}
				sessionID = &s
			}
			ctx.Out.Say(ctx.Statusline.Render(sessionID))
			ctx.SetResult(errs.ExitOK, nil)
			return nil
		},
	}
	cmd.Flags().BoolVar(&install, "install", false, "write the status line into settings")
	cmd.Flags().BoolVar(&uninstall, "uninstall", false, "restore the previous status line")
	cmd.Flags().BoolVar(&status, "status", false, "report configured, not configured or shadowed")
	cmd.Flags().BoolVar(&user, "user", false, "act on the user settings instead of the project")
	addFullFlag(ctx, cmd)
	return cmd
}

func newTasklistCommand(ctx *Context) *cobra.Command {
	var install, user bool
	cmd := &cobra.Command{
		Use:   "tasklist",
		Short: "install or query the task-list mirror environment",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("tasklist")
			if install {
				root := ctx.Root
				if user {
					root = ""
				}
				lines, code, err := ctx.Integrations.SetTasklist(root, user)
				if err != nil {
					return err
				}
				for _, line := range lines {
					ctx.Out.Say(line)
				}
				ctx.SetResult(code, nil)
				return nil
			}
			line := ctx.Integrations.TasklistLine(ctx.Root)
			ctx.Out.Say("tasklist: " + line)
			ctx.SetResult(errs.ExitOK, map[string]any{"tasklist": line})
			return nil
		},
	}
	cmd.Flags().BoolVar(&install, "install", false, "enable the harness task tools in settings")
	cmd.Flags().BoolVar(&user, "user", false, "act on the user settings instead of the project")
	addFullFlag(ctx, cmd)
	return cmd
}

func newAllowCommand(ctx *Context) *cobra.Command {
	var install, status, all, user bool
	var groups string
	cmd := &cobra.Command{
		Use:   "allow",
		Short: "propose or install permission allow rules for this project",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("allow")
			if install {
				var chosen []string
				for _, token := range splitComma(groups) {
					if token != "" {
						chosen = append(chosen, token)
					}
				}
				lines, code, err := ctx.Integrations.InstallAllow(ctx.Root, user, chosen, all)
				if err != nil {
					return err
				}
				for _, line := range lines {
					ctx.Out.Say(line)
				}
				ctx.SetResult(code, nil)
				return nil
			}
			lines, data := ctx.Integrations.GroupLines(ctx.Root)
			for _, line := range lines {
				ctx.Out.Say(line)
			}
			ctx.SetResult(errs.ExitOK, data)
			return nil
		},
	}
	cmd.Flags().BoolVar(&install, "install", false, "add the chosen groups' rules to the settings allow list")
	cmd.Flags().BoolVar(&status, "status", false, "list the detected groups and rule presence without installing (read-only)")
	cmd.Flags().StringVar(&groups, "groups", "", "comma-separated group names to install (we, go, rust, node, python, git)")
	cmd.Flags().BoolVar(&all, "all", false, "install every detected group")
	cmd.Flags().BoolVar(&user, "user", false, "act on the user settings instead of the project")
	addFullFlag(ctx, cmd)
	return cmd
}
