# howler-cli

A command-line interface for configuring a Howler arcade controller.

`howler-cli` is a thin adapter over [`howler-controller`](../howler-controller):
every command translates flags into a library call (or, for `read-file`,
a YAML profile) and prints the result. It configures the Howler's
joysticks, buttons, and accelerometer, remaps them to joystick,
keyboard, mouse, and axis outputs, controls its 32 RGB LEDs, and can
restore factory defaults. `--help` never touches hardware; all other
commands open the device lazily and close it on exit.

## Build and run

Requirements: Go 1.26 or later (per `go.mod`), a C compiler, and the libusb 1.0
development headers (`libusb-1.0-0-dev` on Debian/Ubuntu) — inherited
from `howler-controller`'s cgo dependency. The controller repository
must be checked out beside this directory: `go.mod` uses a local
`replace` until there is a tagged library release.

```sh
make build          # produces ./howler-cli
# or
go run . --help
```

Select a device with the global `--device` / `-d` flag (index among
matching controllers, default `0`):

```sh
howler-cli --device 1 show-firmware-revision
```

## Commands

### Map an input

Inputs are named `joy1up`, `button1`, `xaxis` (accelerometer), and so on. Use
`show-control-inputs` to list the valid names, and the `show-*` listing
commands to see valid keys, modifiers, buttons, and functions.

```sh
# Keyboard key, optionally with a modifier
howler-cli set-keyboard-button --input button1 --key z --modifier left-shift

# Joystick button (joystick defaults to joystick1)
howler-cli set-joystick-button --input button1 --joystick 2 --button 5

# Mouse button (1-3)
howler-cli set-mouse-button --input button1 --button 1

# Mouse axis — only joy3up, joy3left, and joy4left accept these, and
# each write also configures the partner input in its quadrature pair
howler-cli set-mouse-axis --input joy3up --axis mousexaxis

# Digital axis, value -127..127
howler-cli set-joystick-digital --input joy1up --function joy1_digitalyaxis --value -127

# Analog axis
howler-cli set-joystick-analog --input joy1up --function joy1_analogyaxis
```

Aliases: `setkb`, `setjb`, `setmb`, `setma`, `setjd`, `setja`.

### LEDs

```sh
howler-cli set-led --input button1 --color red           # current color (volatile)
howler-cli set-led-default --input button1 --color red   # persistent EEPROM default
```

Colors are named (`red`, `green`, `off`, `white`, …) or `rgb: R,G,B`.

### Profiles

Apply a whole named configuration from a YAML file — the format is
shared with `howler-server` and documented in
[`howler-controller`](../howler-controller):

```sh
howler-cli read-file --path profile.yaml [--sleep 100]
```

`--sleep` pauses that many milliseconds between LED changes. Every
entry is attempted and errors are logged rather than aborting the
file, so a partially bad profile still applies its good entries.
Example files live in [`tests/`](tests/) (e.g. `mario.yaml`).

### Inspect and reset

```sh
howler-cli show-control-settings    # current input mappings
howler-cli show-led-settings        # current LED colors
howler-cli show-firmware-revision
howler-cli reset-defaults           # restore EEPROM defaults
```

`reset-defaults` (alias `defaults`) does not reset LED defaults. Due
to a firmware RAM-reload issue, power-cycle the controller after a
reset for the defaults to take effect.

## Caveats

- **Writes go straight to EEPROM.** Input mappings and default LED
  colors are persistent and there is no undo; inspect with the
  `show-*` commands first if unsure.
- **Application is not atomic.** A bad entry in a profile does not
  roll back earlier writes.
- **Mouse-axis pairs are coupled** — see the `set-mouse-axis` note
  above.
- **Not hardware-validated.** Commands are tested against fake
  transports via the library; physical-device behavior has not been
  verified against real hardware.

## Development

```sh
make test   # go test ./...
make vet    # go vet ./...
make build  # go build -o howler-cli .
make clean
```

The only test in this module pins the `tests/*.yaml` fixtures against
the library's profile parser; the protocol and mapping logic itself is
tested in `howler-controller`.
