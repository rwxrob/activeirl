// Command activeirl is a thin command line client for the activeirld API.
// Anything the Android app can do can be done with it.
package main

import (
	"github.com/rwxrob/activeirl/internal/ctl"
	"github.com/rwxrob/activeirl/internal/logfile"
	_ "github.com/rwxrob/activeirl/internal/settings" // shared settings file
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
	"github.com/rwxrob/bonzai/vars"
)

func main() { logfile.Run("activeirl", func() { Cmd.Exec() }) }

var Cmd = &bonzai.Cmd{
	Name:  "activeirl",
	Short: "control OBS through the ActiveIRL daemon",
	Comp:  comp.Cmds,
	Cmds:  []*bonzai.Cmd{help.Cmd.AsHidden(), ctl.StatusCmd, ctl.SceneCmd, ctl.StreamCmd, ctl.RecordCmd, ctl.MuteCmd, vars.Cmd},
	Def:   ctl.StatusCmd,
}
