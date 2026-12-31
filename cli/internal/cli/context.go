package cli

import (
	"io"
	"time"

	"github.com/F2077/we/cli/internal/build"
	"github.com/F2077/we/cli/internal/config"
	"github.com/F2077/we/cli/internal/git"
	"github.com/F2077/we/cli/internal/hook"
	"github.com/F2077/we/cli/internal/integrations"
	"github.com/F2077/we/cli/internal/render"
	"github.com/F2077/we/cli/internal/statusline"
)

type Result struct {
	ExitCode int
	Data     any
}

type Context struct {
	In     io.Reader
	Out    *render.Output
	Getenv func(string) string
	Now    func() time.Time
	Getwd  func() (string, error)
	Git    git.Runner

	Config       *config.Service
	Build        *build.Service
	Statusline   *statusline.Service
	Integrations *integrations.Service
	Hook         *hook.Service

	Version string
	Root    string

	JSON bool
	Full bool

	Ran      bool
	VerbPath string
	Result   *Result

	OutPath    string
	OutPathSet bool

	RawHandled bool
	RawExit    int
}

func (c *Context) Start(verb string) {
	c.Ran = true
	c.VerbPath = verb
}

func (c *Context) SetResult(code int, data any) {
	c.Result = &Result{ExitCode: code, Data: data}
}
