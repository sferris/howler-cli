package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

/*
  Name: "input",
  --
  Name: "modifier",
  --
  Name: "key",
*/

var txtKeyboardButton = `
This command will set a controller input to emit a keyboard key

- Inputs: %s

- Keys: %s

- Modifiers: %s
`

var usageKeyboardButton = "Set input to emit a keyboard key"
var descKeyboardButton = fmt.Sprintf(
	txtKeyboardButton,
	fmt.Sprintf("\n%s", ControlInputNameByCapability(howler.CapKeyboardButton)),
	fmt.Sprintf("\n%s", KeyNames()),
	fmt.Sprintf("\n%s", ModifierNames()),
)

func setKeyboardButton(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.InputProfile{
		Input:    c.String("input"),
		Type:     "keyboard",
		Value:    c.String("key"),
		Modifier: c.String("modifier"),
	}).Apply(controller)
}
