// Package ctl holds the subcommands of the activeirl command line tool. Each
// one turns its arguments into one API command and prints the reply; there is
// no other logic here.
package ctl

import (
	"context"
	"encoding/json"
	"fmt"

	"time"

	"github.com/rwxrob/activeirl/internal/client"
	"github.com/rwxrob/activeirl/internal/logfile"
	"github.com/rwxrob/activeirl/internal/protocol"
	"github.com/rwxrob/bonzai"
	"github.com/rwxrob/bonzai/cmds/help"
	"github.com/rwxrob/bonzai/comp"
	"github.com/rwxrob/bonzai/vars"
)

// send connects, sends one command and prints the reply as indented JSON.
func send(cmdType string, data any) error {
	url := vars.Fetch("ACTIVEIRL_URL", "URL", "ws://127.0.0.1:8750/ws")
	token := vars.Fetch("ACTIVEIRL_TOKEN", "Token", "")
	if token == "" {
		return fmt.Errorf("no token: run \"activeirld setup\" first")
	}
	logfile.Logf("activeirl: sending %s to %s", cmdType, url)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := client.Dial(ctx, url, token)
	if err != nil {
		return err
	}
	defer c.Close()
	reply, err := c.Call(ctx, cmdType, data)
	if err != nil {
		return err
	}
	if len(reply) == 0 {
		return nil
	}
	var pretty any
	if json.Unmarshal(reply, &pretty) != nil {
		fmt.Fprintln(logfile.Out, string(reply))
		return nil
	}
	out, _ := json.MarshalIndent(pretty, "", "  ")
	fmt.Fprintln(logfile.Out, string(out))
	return nil
}

// simple makes a subcommand that sends one command with no arguments.
func simple(name, short, cmdType string) *bonzai.Cmd {
	return &bonzai.Cmd{
		Name: name, Short: short, NoArgs: true,
		Do: logfile.Logged("activeirl "+cmdType, func(*bonzai.Cmd, ...string) error { return send(cmdType, nil) }),
	}
}

var StatusCmd = simple("status", "show the OBS stream status", protocol.CmdStatus)

var SceneCmd = &bonzai.Cmd{
	Name:  "scene",
	Short: "list scenes or switch the current scene",
	Comp:  comp.Cmds,
	Cmds: []*bonzai.Cmd{
		help.Cmd.AsHidden(),
		simple("list", "list the scenes", protocol.CmdSceneList),
		{
			Name: "set", Short: "switch to the named scene", Usage: "<name>", NumArgs: 1,
			Do: logfile.Logged("activeirl scene set", func(_ *bonzai.Cmd, args ...string) error {
				return send(protocol.CmdSceneSet, protocol.SceneSetRequest{Name: args[0]})
			}),
		},
	},
}

func startStop(name, short, startType, stopType string) *bonzai.Cmd {
	return &bonzai.Cmd{
		Name: name, Short: short, Comp: comp.Cmds,
		Cmds: []*bonzai.Cmd{
			help.Cmd.AsHidden(),
			simple("start", "start "+name, startType),
			simple("stop", "stop "+name, stopType),
		},
	}
}

var StreamCmd = startStop("stream", "start or stop the stream", protocol.CmdStreamStart, protocol.CmdStreamStop)
var RecordCmd = startStop("record", "start or stop recording", protocol.CmdRecordStart, protocol.CmdRecordStop)

var MuteCmd = &bonzai.Cmd{
	Name: "mute", Short: "mute or unmute an input", Usage: "<input> on|off", NumArgs: 2,
	Do: logfile.Logged("activeirl mute", func(_ *bonzai.Cmd, args ...string) error {
		switch args[1] {
		case "on":
			return send(protocol.CmdInputMute, protocol.InputMuteRequest{Input: args[0], Muted: true})
		case "off":
			return send(protocol.CmdInputMute, protocol.InputMuteRequest{Input: args[0], Muted: false})
		}
		return fmt.Errorf("second argument must be on or off")
	}),
}
