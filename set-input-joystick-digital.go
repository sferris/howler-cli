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
  --
  Name: "value",
*/

var txtJoystickDigital = `
This command will set a controller input to emit digital joystick movements

Inputs: %s

Functions: %s

Value: Any number between -127 and 127
`

var usageJoystickDigital = "Set input to emit digital joystick movements"
var descJoystickDigital = fmt.Sprintf(
	txtJoystickDigital,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapJoystickDigital)),
	fmt.Sprintf("\n%s", ControlFunctionNameByCapability(howler.CapJoystickDigital)),
)

func setJoystickDigital(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input: c.String("input"),
		Type:  c.String("function"),
		Value: c.String("value"),
	}).Apply(controller)
}
