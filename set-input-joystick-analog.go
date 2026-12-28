package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

/*
  Name: "input",
  --
  Name: "function",
*/

var txtJoystickAnalog = `
This command will set a controller input to emit analog joystick movements.

Inputs: %s

Functions: %s
`

var usageJoystickAnalog = "Set input to emit analog joystick movements"
var descJoystickAnalog = fmt.Sprintf(
	txtJoystickAnalog,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapJoystickAnalog)),
	fmt.Sprintf("\n%s", ControlFunctionNameByCapability(howler.CapJoystickAnalog)),
)

func setJoystickAnalog(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input: c.String("input"),
		Type:  c.String("function"),
	}).Apply(controller)
}
