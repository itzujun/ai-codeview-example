// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"
	"runtime/debug"

	"github.com/itzujun/ai-codeview-example/internal/config"
	"github.com/itzujun/ai-codeview-example/internal/handler"
	"github.com/itzujun/ai-codeview-example/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

// version is set at build time when the build has no access to .git, for example in Docker:
//
//	go build -ldflags "-X main.version=$(git rev-parse HEAD)" .
var version string

var configFile = flag.String("f", "etc/example-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// Panic line numbers only make sense together with the commit they were built from.
	logx.AddGlobalFields(logx.Field("commit", commit()))

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// A crash that kills the process is not a JSON log, so print the commit in plain text too.
	fmt.Printf("Starting server at %s:%d, commit=%s\n", c.Host, c.Port, commit())
	server.Start()
}

func commit() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" {
				return s.Value
			}
		}
	}

	return "unknown"
}
