package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/task"
)

func loadForClose(root string) (*task.State, error) {
	st, err := task.LoadState(root)
	if err != nil {
		if e, ok := err.(*errs.ExitError); ok && e.Name == "NoTask" {
			return nil, &errs.ExitError{
				Message: "no live task to close",
				Code:    errs.ExitNoTask,
				Remedy:  "already closed or never started; see .we/archives",
				Name:    "WeError",
			}
		}
		return nil, err
	}
	return st, nil
}

func requireDoneReady(st *task.State) error {
	if st.Phase != "build" {
		return errs.Blocked(
			fmt.Sprintf("done needs the build phase, not %s", st.Phase),
			"finish the build steps, or abandon the task with /we:drop",
		)
	}
	total := len(st.Steps)
	if total > 0 && st.Cursor < total {
		open := total - st.Cursor
		word := "steps"
		if open == 1 {
			word = "step"
		}
		return errs.Blocked(
			fmt.Sprintf("the build has %d open %s; close them before wrapping up", open, word),
			"continue the build per references/build.md",
		)
	}
	return nil
}

func newDoneCommand(ctx *Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "done",
		Short: "finish the task and clear the live state; needs a completed build",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("done")
			root := ctx.Root
			st, err := loadForClose(root)
			if err != nil {
				return err
			}
			if err := requireDoneReady(st); err != nil {
				return err
			}
			now := ctx.Now()
			seconds := task.ActivityTotal(root, st.ID, now)
			target, err := task.WriteArchive(st, "finished", "", seconds, now, ctx.Git.MainWorktree(root))
			if err != nil {
				return errs.Blocked(err.Error(), "")
			}
			task.ClearActivity(root)
			task.RemoveState(root)
			targetSlash := toSlashPath(target)
			ctx.Out.Say("task finished; archived: " + targetSlash)
			ctx.Out.Say(fmt.Sprintf("active_seconds: %d", seconds))
			ctx.SetResult(errs.ExitOK, map[string]any{
				"task":           nil,
				"archived":       targetSlash,
				"active_seconds": seconds,
			})
			return nil
		},
	}
	addFullFlag(ctx, cmd)
	return cmd
}

func newDropCommand(ctx *Context) *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "drop",
		Short: "abandon the task and clear the live state",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("drop")
			root := ctx.Root
			st, err := loadForClose(root)
			if err != nil {
				return err
			}
			if reason == "" {
				reason = "no reason given"
			}
			now := ctx.Now()
			seconds := task.ActivityTotal(root, st.ID, now)
			target, err := task.WriteArchive(st, "abandoned", reason, seconds, now, ctx.Git.MainWorktree(root))
			if err != nil {
				return errs.Blocked(err.Error(), "")
			}
			task.ClearActivity(root)
			task.RemoveState(root)
			if st.Phase == "plan" {
				task.AllowPlanExit(root, ctx.Getenv("CLAUDE_CODE_SESSION_ID"), st.ID, st.PlanFile)
			}
			targetSlash := toSlashPath(target)
			ctx.Out.Say(fmt.Sprintf("task dropped: %s; archived: %s", reason, targetSlash))
			ctx.Out.Say(fmt.Sprintf("active_seconds: %d", seconds))
			ctx.SetResult(errs.ExitOK, map[string]any{
				"task":           nil,
				"archived":       targetSlash,
				"reason":         reason,
				"active_seconds": seconds,
			})
			return nil
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "why the task is abandoned")
	addFullFlag(ctx, cmd)
	return cmd
}
