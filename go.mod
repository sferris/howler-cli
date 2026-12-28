module github.com/sferris/howler-cli

go 1.26.0

replace github.com/sferris/howler-controller => ../howler-controller

require (
	github.com/sferris/howler-controller v0.0.0-00010101000000-000000000000
	github.com/urfave/cli/v2 v2.27.7
	golang.org/x/sys v0.51.0
	gopkg.in/yaml.v2 v2.4.0
)

require (
	github.com/cpuguy83/go-md2man/v2 v2.0.7 // indirect
	github.com/google/gousb v1.1.3 // indirect
	github.com/russross/blackfriday/v2 v2.1.0 // indirect
	github.com/xrash/smetrics v0.0.0-20240521201337-686a1a2994c1 // indirect
)
