package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/F2077/we/cli/internal/build"
	"github.com/F2077/we/cli/internal/cli"
	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/hook"
	"github.com/F2077/we/cli/internal/integrations"
	"github.com/F2077/we/cli/internal/jsonx"
	"github.com/F2077/we/cli/internal/render"
	"github.com/F2077/we/cli/internal/statusline"
	"github.com/F2077/we/cli/internal/task"
	"github.com/F2077/we/cli/internal/version"
)

type App struct {
	In         io.Reader
	Out        io.Writer
	Err        io.Writer
	Getenv     func(string) string
	Now        func() time.Time
	Getwd      func() (string, error)
	Git        git.Runner
	Version    string
	PluginRoot string
}

func New() *App {
	return &App{
		In:      os.Stdin,
		Out:     os.Stdout,
		Err:     os.Stderr,
		Getenv:  os.Getenv,
		Now:     time.Now,
		Getwd:   os.Getwd,
		Git:     git.NewExec(),
		Version: version.String(),
	}
}

func containsToken(argv []string, want string) bool {
	for _, tok := range argv {
		if tok == want {
			return true
		}
	}
	return false
}

func resolveRoot(a *App) string {
	start := a.Getenv("CLAUDE_PROJECT_DIR")
	if start == "" {
		start, _ = a.Getwd()
	}
	if found := task.FindRoot(start, a.Git); found != "" {
		return found
	}
	if top := a.Git.TopLevel(start); top != "" {
		return top
	}
	return start
}

func payloadOf(res *cli.Result) any {
	if res.Data != nil {
		return res.Data
	}
	return map[string]any{"exit_code": res.ExitCode}
}

var transitions = map[string]bool{
	"init":          true,
	"build start":   true,
	"build advance": true,
	"build prev":    true,
	"review result": true,
	"done":          true,
	"drop":          true,
}

func attachNext(verb string, res *cli.Result, out *render.Output) {
	if !transitions[verb] {
		return
	}
	obligation := ""
	switch verb {
	case "build start", "build advance", "build prev":
		if st, ok := res.Data.(*task.State); ok {
			obligation = task.NextBuild(st)
		}
	case "review result":
		if m, ok := res.Data.(map[string]any); ok {
			obligation = task.NextReviewResult(m)
		}
	default:
		obligation, _ = task.StaticNext(verb)
	}
	switch d := res.Data.(type) {
	case *task.State:
		d.Next = obligation
	case map[string]any:
		d["next"] = obligation
	}
	out.SayFirst("next: " + obligation)
}

func (a *App) Run(argv []string) int {
	root := resolveRoot(a)
	cfg := config.New(a.Git, a.Getenv, a.Now)
	sl := statusline.New(a.Git, cfg, a.Getenv, a.Now, a.PluginRoot)
	sl.Getwd = a.Getwd
	ctx := &cli.Context{
		In:           a.In,
		Out:          render.New(),
		Getenv:       a.Getenv,
		Now:          a.Now,
		Getwd:        a.Getwd,
		Git:          a.Git,
		Config:       cfg,
		Build:        build.New(a.Git),
		Statusline:   sl,
		Integrations: integrations.New(a.Git, cfg, a.Getenv),
		Hook:         hook.New(a.Git, a.Now, a.Getenv, a.Getwd, sl),
		Version:      a.Version,
		Root:         root,
	}
	rootCmd := cli.NewRoot(ctx)
	rootCmd.SetOut(a.Out)
	rootCmd.SetErr(a.Err)
	rootCmd.SetArgs(argv)

	err := rootCmd.Execute()
	jsonRequested := containsToken(argv, "--json")
	jsonMode := ctx.JSON || jsonRequested
	if err == nil && ctx.RawHandled {
		return ctx.RawExit
	}
	if err == nil && !ctx.Ran {
		return errs.ExitOK
	}
	if err != nil {
		parseMode := !ctx.Ran
		var exitErr *errs.ExitError
		if !errors.As(err, &exitErr) {
			if parseMode {
				msg := cli.AppendFlagSuggestion(rootCmd, err.Error())
				exitErr = &errs.ExitError{
					Message: msg,
					Code:    errs.ExitUsage,
					Remedy:  "run we --help",
					Name:    "UsageError",
				}
			} else {
				exitErr = &errs.ExitError{
					Message: err.Error(),
					Code:    errs.ExitBlocked,
					Remedy:  "",
					Name:    "WeError",
				}
			}
		}
		return a.renderError(ctx, exitErr, parseMode, jsonMode)
	}

	res := ctx.Result
	if res == nil {
		res = &cli.Result{ExitCode: errs.ExitOK}
	}
	attachNext(ctx.VerbPath, res, ctx.Out)
	payload := payloadOf(res)
	if ctx.OutPathSet && ctx.OutPath != "" {
		if werr := jsonx.WriteLine(ctx.OutPath, payload); werr != nil {
			exitErr := &errs.ExitError{
				Message: "cannot write the result file: " + werr.Error(),
				Code:    errs.ExitUsage,
				Remedy:  "pass a writable path whose parent directory exists",
				Name:    "WeError",
			}
			return a.renderError(ctx, exitErr, false, jsonMode)
		}
		ctx.Out.Say("result written: " + filepath.ToSlash(ctx.OutPath))
	}
	if jsonMode {
		render.WriteJSON(a.Out, payload)
	} else {
		render.WriteText(a.Out, ctx.Out, ctx.Full)
	}
	return res.ExitCode
}

func (a *App) renderError(ctx *cli.Context, exitErr *errs.ExitError, parseMode, jsonMode bool) int {
	code := exitErr.Code
	if code == 0 {
		code = errs.ExitBlocked
	}
	name := exitErr.Name
	if name == "" {
		name = "WeError"
	}
	if jsonMode {
		message := exitErr.Message
		remedy := exitErr.Remedy
		if parseMode {
			name = "UsageError"
			message = "invalid arguments"
			remedy = "run we --help"
		}
		render.WriteJSON(a.Out, map[string]any{"error": map[string]any{
			"exit_code": code,
			"name":      name,
			"message":   message,
			"remedy":    remedy,
		}})
		return code
	}
	render.WriteText(a.Out, ctx.Out, ctx.Full)
	fmt.Fprintf(a.Err, "we: %s\n", exitErr.Message)
	if exitErr.Remedy != "" {
		fmt.Fprintf(a.Err, "hint: %s\n", exitErr.Remedy)
	}
	return code
}
