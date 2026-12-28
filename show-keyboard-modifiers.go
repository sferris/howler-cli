package main

import (
  "fmt"

  "github.com/urfave/cli/v2"

  //howler "github.com/sferris/howler-controller"
)

func showKeyboardModifiers(c *cli.Context) error {
  fmt.Print("Valid keyboard modifier names:\n")
  fmt.Println( ModifierNames() );
  return nil
}

