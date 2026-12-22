// Command activeirld runs next to OBS, bridges obs-websocket to the
// ActiveIRL clients, and serves an authenticated WebSocket API.
package main

import (
	"github.com/rwxrob/activeirl/internal/logfile"
	"github.com/rwxrob/activeirl/internal/serve"
	_ "github.com/rwxrob/activeirl/internal/settings" // shared settings file
	"github.com/rwxrob/activeirl/internal/setup"
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
)

func main() { logfile.Run("activeirld", func() { Cmd.Exec() }) }

var Cmd = &bonzai.Cmd{
	Name:  "activeirld",
	Short: "daemon that controls OBS for ActiveIRL clients",
	Comp:  comp.Cmds,
	Cmds:  []*bonzai.Cmd{help.Cmd.AsHidden(), serve.Cmd, setup.Cmd},
	Def:   serve.Cmd,
}
