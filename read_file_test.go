package main

import (
	"os"
	"testing"

	howler "github.com/sferris/howler-controller"
)

// The YAML files under tests/ are the historical read-file fixtures.
// They must keep parsing through the library profile model.
func TestProfileFixturesParse(t *testing.T) {
	cases := []struct {
		file       string
		wantInputs int
		wantLEDs   int
		wantCustom int
	}{
		{"tests/mario.yaml", 4, 3, 1},
		{"tests/test-leds.yaml", 0, 14, 0},
		{"tests/test-leds-on.yaml", 0, 32, 0},
		{"tests/test-leds-default-off.yaml", 0, 32, 0},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			source, err := os.ReadFile(tc.file)
			if err != nil {
				t.Fatal(err)
			}
			p, err := howler.ParseProfile(source)
			if err != nil {
				t.Fatalf("ParseProfile(%s): %v", tc.file, err)
			}
			if len(p.Inputs) != tc.wantInputs {
				t.Errorf("%s: %d inputs, want %d", tc.file, len(p.Inputs), tc.wantInputs)
			}
			if len(p.LEDs) != tc.wantLEDs {
				t.Errorf("%s: %d LEDs, want %d", tc.file, len(p.LEDs), tc.wantLEDs)
			}
			if len(p.Colors) != tc.wantCustom {
				t.Errorf("%s: %d custom colors, want %d", tc.file, len(p.Colors), tc.wantCustom)
			}
		})
	}
}
