package version

import (
	_ "embed"
	"runtime/debug"
	"strings"

	"github.com/Masterminds/semver/v3"
)

//go:embed VERSION
var embedded string

var override string

func resolve(over, build string) string {
	if over != "" {
		return over
	}
	if build != "" && build != "(devel)" {
		return build
	}
	return embedded
}

func String() string {
	buildVersion := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		buildVersion = info.Main.Version
	}
	raw := strings.TrimSpace(strings.TrimPrefix(resolve(override, buildVersion), "v"))
	v, err := semver.StrictNewVersion(raw)
	if err != nil {
		return raw
	}
	return v.String()
}

func Valid() error {
	_, err := semver.StrictNewVersion(strings.TrimSpace(strings.TrimPrefix(embedded, "v")))
	return err
}
