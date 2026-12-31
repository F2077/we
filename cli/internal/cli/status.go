package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/task"
)

var kindLabels = map[string]string{
	"fix":          "fix",
	"user-review":  "user review",
	"agent-review": "agent review",
}

func statusSummary(st *task.State) string {
	if st == nil {
		return "task=- phase=- status=none"
	}
	kind := ""
	if st.Phase == "build" {
		kind = st.CurrentStepKind()
	}
	if kind == "" {
		kind = "-"
	}
	approved := "no"
	if st.PlanApproved {
		approved = "yes"
	}
	phase := st.Phase
	if phase == "" {
		phase = "-"
	}
	title := st.Title
	if title == "" {
		title = "-"
	}
	return fmt.Sprintf("task=%s phase=%s cursor=%d steps=%d kind=%s approved=%s",
		title, phase, st.Cursor, len(st.Steps), kind, approved)
}

func newStatusCommand(ctx *Context) *cobra.Command {
	var summary bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "report the live task, or none",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("status")
			st, err := task.LoadState(ctx.Root)
			if err != nil {
				if e, ok := err.(*errs.ExitError); ok && e.Name == "NoTask" {
					st = nil
				} else {
					return err
				}
			}
			var payload any = map[string]any{"task": nil}
			if st != nil {
				payload = st
			}
			if summary {
				ctx.Out.Say(statusSummary(st))
			} else if st == nil {
				ctx.Out.Say("we: no task")
			} else {
				title := st.Title
				if title == "" {
					title = "-"
				}
				phase := st.Phase
				if phase == "" {
					phase = "-"
				}
				ctx.Out.Say("task:  " + title)
				ctx.Out.Say("phase: " + phase)
				if st.Phase == "plan" {
					approved := "no"
					if st.PlanApproved {
						approved = "yes"
					}
					ctx.Out.Say("approved: " + approved)
				}
				if st.Phase == "build" {
					total := len(st.Steps)
					cursor := st.Cursor
					if total > 0 && cursor >= total {
						ctx.Out.Say(fmt.Sprintf("step:  %d/%d (done)", total, total))
					} else {
						current := cursor + 1
						if total > 0 && current > total {
							current = total
						}
						kind := st.StepKind(cursor)
						label := kindLabels[kind]
						suffix := ""
						if label != "" {
							suffix = " (" + label + ")"
						}
						stepLabel := st.StepLabel(cursor)
						tail := ""
						if stepLabel != "" {
							tail = " [" + stepLabel + "]"
						}
						if total > 0 {
							ctx.Out.Say(fmt.Sprintf("step:  %d/%d%s%s", current, total, suffix, tail))
						} else {
							ctx.Out.Say(fmt.Sprintf("step:  %d%s%s", current, suffix, tail))
						}
					}
					anchor := st.ReviewedHead
					if len(anchor) > 12 {
						anchor = anchor[:12]
					}
					if anchor == "" {
						anchor = "-"
					}
					ctx.Out.Say("snapshot:  " + anchor)
				}
				if st.Branch != "" {
					ctx.Out.Say("branch: " + st.Branch)
				}
			}
			ctx.SetResult(errs.ExitOK, payload)
			return nil
		},
	}
	cmd.Flags().BoolVar(&summary, "summary", false, "emit one key=value line for hooks")
	addFullFlag(ctx, cmd)
	return cmd
}

func newApproveCommand(ctx *Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "approve <phase>",
		Short: "record the user's approval of a phase",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("approve")
			if len(args) == 0 {
				return errs.Usage("run we --help", "the following arguments are required: phase")
			}
			if len(args) > 1 {
				return errs.Usage("run we --help", "unrecognized arguments: "+strings.Join(args[1:], " "))
			}
			if !contains([]string{"plan"}, args[0]) {
				return invalidChoice("phase", args[0], []string{"plan"})
			}
			st, err := task.LoadState(ctx.Root)
			if err != nil {
				return err
			}
			if st.Phase != "plan" {
				ctx.Out.Say("approve: no plan phase to approve")
				ctx.SetResult(errs.ExitOK, st)
				return nil
			}
			if st.PlanApproved {
				ctx.Out.Say("plan already approved")
				ctx.SetResult(errs.ExitOK, st)
				return nil
			}
			st.PlanApproved = true
			if err := task.SaveState(ctx.Root, st); err != nil {
				return errs.Blocked(err.Error(), "")
			}
			ctx.Out.Say("plan approved")
			loaded, err := task.LoadState(ctx.Root)
			if err != nil {
				return err
			}
			ctx.SetResult(errs.ExitOK, loaded)
			return nil
		},
	}
	addFullFlag(ctx, cmd)
	return cmd
}

func newPlanFileCommand(ctx *Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan-file <path>",
		Short: "record the plan file path (the hooks record it themselves; manual repair)",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("plan-file")
			if len(args) == 0 {
				return errs.Usage("run we --help", "the following arguments are required: path")
			}
			if len(args) > 1 {
				return errs.Usage("run we --help", "unrecognized arguments: "+strings.Join(args[1:], " "))
			}
			if _, err := task.LoadState(ctx.Root); err != nil {
				ctx.SetResult(errs.ExitOK, nil)
				return nil
			}
			st, err := task.LoadState(ctx.Root)
			if err != nil {
				return err
			}
			st.PlanFile = args[0]
			if err := task.SaveState(ctx.Root, st); err != nil {
				return errs.Blocked(err.Error(), "")
			}
			ctx.Out.Say("plan file: " + args[0])
			loaded, err := task.LoadState(ctx.Root)
			if err != nil {
				return err
			}
			ctx.SetResult(errs.ExitOK, loaded)
			return nil
		},
	}
	addFullFlag(ctx, cmd)
	return cmd
}

func newActivityCommand(ctx *Context) *cobra.Command {
	var session string
	cmd := &cobra.Command{
		Use:   "activity <event>",
		Short: "record an activity boundary for the live task's active-time total",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("activity")
			if len(args) == 0 {
				return errs.Usage("run we --help", "the following arguments are required: event")
			}
			if len(args) > 1 {
				return errs.Usage("run we --help", "unrecognized arguments: "+strings.Join(args[1:], " "))
			}
			events := []string{"start", "stop", "pause", "resume"}
			if !contains(events, args[0]) {
				return invalidChoice("event", args[0], events)
			}
			st, err := task.LoadState(ctx.Root)
			if err != nil {
				ctx.SetResult(errs.ExitOK, map[string]any{"task": nil})
				return nil
			}
			owner := st.SessionID
			if owner != "" && session != owner {
				ctx.SetResult(errs.ExitOK, map[string]any{"task": nil})
				return nil
			}
			taskID := st.ID
			now := ctx.Now()
			switch args[0] {
			case "start":
				task.ActivityStart(ctx.Root, taskID, now)
			case "stop", "pause":
				task.ActivitySettle(ctx.Root, taskID, now)
			case "resume":
				task.ActivityResume(ctx.Root, taskID, now)
			}
			seconds := task.ActivityTotal(ctx.Root, taskID, ctx.Now())
			ctx.Out.Say(fmt.Sprintf("active_seconds: %d", seconds))
			ctx.SetResult(errs.ExitOK, map[string]any{"active_seconds": seconds})
			return nil
		},
	}
	cmd.Flags().StringVar(&session, "session", "", "the hook payload's session id; another session is ignored")
	addFullFlag(ctx, cmd)
	return cmd
}

func newSettingsCommand(ctx *Context) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "settings",
		Short: "print the resolved project settings",
		Args:  exactArgs(0, ""),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("settings")
			lessons := "off"
			if ctx.Config.LessonsEnabled(ctx.Root) {
				lessons = "on"
			}
			data := map[string]string{
				"lessons":        lessons,
				"simplify_agent": ctx.Config.SimplifyAgent(ctx.Root),
				"worktree":       ctx.Config.WorktreePreference(ctx.Root),
			}
			for _, key := range []string{"lessons", "simplify_agent", "worktree"} {
				ctx.Out.Say(key + ": " + data[key])
			}
			ctx.SetResult(errs.ExitOK, data)
			return nil
		},
	}
	addFullFlag(ctx, cmd)
	return cmd
}
