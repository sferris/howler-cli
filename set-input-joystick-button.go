package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

/*
  Name: "input"
  --
  Name: "joystick"
  Default: "joystick1"
  --
  Name: "button"

*/

var txtJoystickButton = `
This command will set a controller input to emit a joystick button press

- Inputs: %s

- Joysticks: %s

- Buttons: %s
`

var usageJoystickButton = "Set input to emit a joystick button"
var descJoystickButton = fmt.Sprintf(
	txtJoystickButton,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapJoystickButton)),
	fmt.Sprintf("\n%s", ControlFunctionNameByCapability(howler.CapJoystickButton)),
	fmt.Sprintf("\n%s", JoystickButtonNames()),
)

func setJoystickButton(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input: c.String("input"),
		Type:  c.String("joystick"),
		Value: c.String("button"),
	}).Apply(controller)
}
