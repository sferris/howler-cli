package main

import (
  "fmt"

  "github.com/urfave/cli/v2"

  //howler "github.com/sferris/howler-controller"
)

func showControlInputs(c *cli.Context) error {
  fmt.Print("Valid Control inputs:\n")
  fmt.Println( ControlInputNames() );

  return nil
}

