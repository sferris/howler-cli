package main

import (
	"log"
	"os"
	"time"

	"github.com/urfave/cli/v2"

	howler "github.com/sferris/howler-controller"
)

func readFile(c *cli.Context) error {
	source, err := os.ReadFile(c.String("path"))
	if err != nil {
		return err
	}

	profile, err := howler.ParseProfile(source)
	if err != nil {
		return err
	}

	if err := openController(); err != nil {
		return err
	}

	// Preserve the old behavior: attempt every entry and report errors,
	// rather than stopping at the first bad one.
	if err := profile.Apply(controller, time.Duration(c.Int("sleep"))*time.Millisecond); err != nil {
		log.Println(err.Error())
	}
	return nil
}
