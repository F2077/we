package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
)

func newBuildCommand(ctx *Context) *cobra.Command {
	buildCmd := &cobra.Command{
		Use:   "build",
		Short: "the build phase",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errs.Usage("run we --help", "the following arguments are required: build_command")
			}
			return invalidChoice("build_command", args[0], []string{"start", "advance", "prev"})
		},
	}
	addFullFlag(ctx, buildCmd)

	var branch, stepKinds string
	var steps int
	start := &cobra.Command{
		Use:   "start",
		Short: "enter build with a branch, step count and step kinds",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("build start")
			var missing []string
			if !cmd.Flags().Changed("branch") {
				missing = append(missing, "--branch")
			}
			if !cmd.Flags().Changed("steps") {
				missing = append(missing, "--steps")
			}
			if len(missing) > 0 {
				return errs.Usage("run we --help", "the following arguments are required: "+strings.Join(missing, ", "))
			}
			st, lines, err := ctx.Build.Start(ctx.Root, branch, steps, stepKinds)
			if err != nil {
				return err
			}
			for _, line := range lines {
				ctx.Out.Say(line)
			}
			ctx.SetResult(errs.ExitOK, st)
			return nil
		},
	}
	start.Flags().StringVar(&branch, "branch", "", "the task branch")
	start.Flags().IntVar(&steps, "steps", 0, "the final number of steps in the build (after any review-step adjustment)")
	start.Flags().StringVar(&stepKinds, "step-kinds", "", "comma-separated step kinds in plan order: build, fix, user-review, agent-review (default: all build)")

	var insert string
	advance := &cobra.Command{
		Use:   "advance",
		Short: "close the current step and move the cursor; records the reviewed snapshot when closing an agent review step",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("build advance")
			st, lines, err := ctx.Build.Advance(ctx.Root, insert)
			if err != nil {
				return err
			}
			for _, line := range lines {
				ctx.Out.Say(line)
			}
			ctx.SetResult(errs.ExitOK, st)
			return nil
		},
	}
	advance.Flags().StringVar(&insert, "insert", "", "comma-separated follow-up step kinds inserted after the closed review step: fix, user-review")

	prev := &cobra.Command{
		Use:   "prev",
		Short: "reopen the last closed user review step, undoing its closing commit",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("build prev")
			st, lines, err := ctx.Build.Prev(ctx.Root)
			if err != nil {
				return err
			}
			for _, line := range lines {
				ctx.Out.Say(line)
			}
			ctx.SetResult(errs.ExitOK, st)
			return nil
		},
	}
	buildCmd.AddCommand(start, advance, prev)
	return buildCmd
}
