package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

/*
  Name: "input",
  --
  Name: "axis",
*/

var txtMouseAxis = `
This command will set a controller input to emit a mouse movements

Inputs: %s

Axis: %s
`

var usageMouseAxis = "Set input to emit mouse movements"
var descMouseAxis = fmt.Sprintf(
	txtMouseAxis,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapMouseAxis)),
	fmt.Sprintf("\n%s", ControlFunctionNameByCapability(howler.CapMouseAxis)),
)

func setMouseAxis(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input: c.String("input"),
		Type:  c.String("axis"),
	}).Apply(controller)
}
