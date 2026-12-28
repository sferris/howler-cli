package main

import (
	"github.com/urfave/cli/v2"
)

func resetDefaults(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}

	_, err := controller.ResetToDefaults()
	return err
}
