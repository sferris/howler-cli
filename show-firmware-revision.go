package main

import (
	"fmt"

	"github.com/urfave/cli/v2"
)

func showFirmwareRevision(c *cli.Context) error {
	if err := openController(); err != nil {
		return err
	}

	fw, _ := controller.GetFWRelease()
	fmt.Printf("Firmware: %d.%d\n", fw.Major, fw.Minor)

	return nil
}
