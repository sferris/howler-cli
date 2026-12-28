package main

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/sferris/howler-controller"
)

func showLEDSettings(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}

	for led := howler.LedMin; led < howler.LedMax; led++ {
		c, _ := controller.GetLEDColor(howler.LedInputs(led))
		fmt.Printf("Led %-15s %s\n",
			fmt.Sprintf("%s:", howler.LedInputs(led)), c.ToIntString())
	}

	return nil
}
