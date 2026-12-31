package cli

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/fsx"
	"github.com/F2077/we/cli/internal/render"
	"github.com/F2077/we/cli/internal/task"
)

const (
	titleMax       = 100
	intentMaxBytes = 64 * 1024
)

func readIntent(intent, intentFile string) (string, error) {
	if intentFile == "" {
		return intent, nil
	}
	raw, err := os.ReadFile(intentFile)
	if err != nil {
		return "", errs.Usage("write the intent to a UTF-8 file and pass its path",
			"cannot read the intent file: "+err.Error())
	}
	if len(raw) > intentMaxBytes {
		return "", errs.Usage("condense the intent; the plan file carries the detail", "the intent file exceeds 64 KiB")
	}
	if !utf8.Valid(raw) {
		return "", errs.Usage("write the intent file as UTF-8", "the intent file is not UTF-8")
	}
	return string(raw), nil
}

func settleWorktree(ctx *Context, root string, here bool) error {
	if here || !ctx.Git.InRepo(root) || ctx.Git.IsLinkedWorktree(root) {
		return nil
	}
	preference := ctx.Config.WorktreePreference(root)
	if preference == "never" {
		return nil
	}
	if preference == "always" {
		return errs.Blocked(
			"the worktree setting is always: the task belongs in its own git worktree",
			"create the task worktree and run init there, or pass --here to keep this checkout",
		)
	}
	return errs.Blocked(
		"the worktree question is not settled (worktree: ask)",
		"ask the user whether the task runs in its own git worktree; to stay in this checkout re-run init with --here, otherwise run init inside the task worktree",
	)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 128 {
			return false
		}
	}
	return true
}

func newInitCommand(ctx *Context) *cobra.Command {
	var title string
	var here bool
	var intent, intentFile string
	cmd := &cobra.Command{
		Use:   "init [description]...",
		Short: "create the task state",
		Args:  cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("init")
			if cmd.Flags().Changed("intent") && cmd.Flags().Changed("intent-file") {
				return errs.Usage("run we --help", "argument --intent: not allowed with argument --intent-file")
			}
			root := ctx.Root
			if fsx.IsFile(task.StatePath(root)) {
				return errs.Blocked("a task is already live in this checkout",
					"finish it with /we:next, or abandon it with /we:drop")
			}
			titleText := title
			if titleText == "" {
				titleText = strings.Join(args, " ")
			}
			titleText = strings.TrimSpace(titleText)
			if titleText == "" {
				return errs.Usage(
					"we init --title <short English title> [--intent <text> | --intent-file <path>]",
					"init needs a task title")
			}
			if !isASCII(titleText) {
				return errs.Usage(
					"condense the user's intent into a short English title; keep the original text in --intent or --intent-file",
					"the title must be English (ASCII)")
			}
			if utf8.RuneCountInString(titleText) > titleMax {
				return errs.Usage(
					"condense it; the original intent belongs in --intent or --intent-file",
					fmt.Sprintf("the title exceeds %d characters", titleMax))
			}
			intentText, err := readIntent(intent, intentFile)
			if err != nil {
				return err
			}
			if err := settleWorktree(ctx, root, here); err != nil {
				return err
			}
			sessionID := strings.TrimSpace(ctx.Getenv("CLAUDE_CODE_SESSION_ID"))
			st := task.DefaultState(titleText, intentText, sessionID)
			if err := task.SaveState(root, st); err != nil {
				return errs.Blocked(err.Error(), "")
			}
			task.ActivityStart(root, st.ID, ctx.Now())
			task.ClearPlanExit(root)
			ctx.Out.Say("task: " + titleText)
			ctx.Out.Say("phase: plan")
			render.NoteUncommitted(ctx.Out, ctx.Git.Uncommitted(root))
			ctx.Statusline.WritePluginMarker(root)
			loaded, err := task.LoadState(root)
			if err != nil {
				return err
			}
			ctx.SetResult(errs.ExitOK, loaded)
			return nil
		},
	}
	cmd.Flags().StringVar(&title, "title", "", "a short English title condensed from the user's intent")
	cmd.Flags().BoolVar(&here, "here", false, "keep the task in this checkout: the user's settled answer to the worktree question")
	cmd.Flags().StringVar(&intent, "intent", "", "the user's original intent text, verbatim")
	cmd.Flags().StringVar(&intentFile, "intent-file", "", "read the intent from this UTF-8 file instead of --intent")
	addFullFlag(ctx, cmd)
	return cmd
}
