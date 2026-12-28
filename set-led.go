package main

import (
	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

func setLED(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}
	return (howler.LEDProfile{
		LED:   c.String("input"),
		Scope: "current",
		Color: c.String("color"),
	}).Apply(controller, nil)
}
