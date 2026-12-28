package main

import (
  "fmt"

  "github.com/urfave/cli/v2"

  //howler "github.com/sferris/howler-controller"
)

func showKeyboardKeys(c *cli.Context) error {
  fmt.Print("Valid keyboard keys:\n")
  fmt.Println( KeyNames() );
  return nil
}

