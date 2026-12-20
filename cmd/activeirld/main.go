// Command activeirld runs next to OBS, bridges obs-websocket to the
// ActiveIRL clients, and serves an authenticated WebSocket API.
package main

import (
	"github.com/rwxrob/activeirl/internal/serve"
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
	"github.com/rwxrob/bonzai/vars"
)

func main() { Cmd.Exec() }

var Cmd = &bonzai.Cmd{
	Name:  "activeirld",
	Short: "daemon that controls OBS for ActiveIRL clients",
	Comp:  comp.Cmds,
	Cmds:  []*bonzai.Cmd{help.Cmd.AsHidden(), serve.Cmd, vars.Cmd},
	Def:   serve.Cmd,
}
