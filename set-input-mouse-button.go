package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

/*
  Name: "input",
  --
  Name: "button",
*/

var txtMouseButton = `
This command will set a controller input to emit a mouse button press

Inputs: %s

Buttons: %s
`

var usageMouseButton = "Set input to emit a mouse button"
var descMouseButton = fmt.Sprintf(
	txtMouseButton,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapMouseButton)),
	fmt.Sprintf("\n%s", MouseButtonNames()),
)

func setMouseButton(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input: c.String("input"),
		Type:  "mouse",
		Value: c.String("button"),
	}).Apply(controller)
}
