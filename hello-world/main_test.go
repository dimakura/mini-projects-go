package main

import (
	"bytes"
	"testing"
)

func TestParseFlagsFromArgs(t *testing.T) {
	tests := []struct {
		testName     string
		args         []string
		wantName     string
		wantGreeting string
		wantReverse  bool
	}{
		{
			testName:     "defaults",
			args:         []string{},
			wantName:     "World",
			wantGreeting: "Hello",
			wantReverse:  false,
		}, {
			testName:     "with name",
			args:         []string{"--name", "Dimitri"},
			wantName:     "Dimitri",
			wantGreeting: "Hello",
			wantReverse:  false,
		}, {
			testName:     "with name (short)",
			args:         []string{"-n", "Dimitri"},
			wantName:     "Dimitri",
			wantGreeting: "Hello",
			wantReverse:  false,
		}, {
			testName:     "with greeting",
			args:         []string{"--greeting", "Hi"},
			wantName:     "World",
			wantGreeting: "Hi",
			wantReverse:  false,
		}, {
			testName:     "with greeting (short)",
			args:         []string{"-g", "Hi"},
			wantName:     "World",
			wantGreeting: "Hi",
			wantReverse:  false,
		}, {
			testName:     "with reverse",
			args:         []string{"--reverse"},
			wantName:     "World",
			wantGreeting: "Hello",
			wantReverse:  true,
		}, {
			testName:     "with reverse (short)",
			args:         []string{"-r"},
			wantName:     "World",
			wantGreeting: "Hello",
			wantReverse:  true,
		}, {
			testName:     "all custom",
			args:         []string{"-n", "Dimitri", "-g", "Hi", "-r"},
			wantName:     "Dimitri",
			wantGreeting: "Hi",
			wantReverse:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			var buf bytes.Buffer
			cfg, err := parseFlagsFromArgs(tt.args, &buf)
			if err != nil {
				t.Fatalf("parseFlagsFromArgs() error: %v", err)
			}

			if cfg.name != tt.wantName {
				t.Errorf("name = %q, want %q", cfg.name, tt.wantName)
			}
			if cfg.greeting != tt.wantGreeting {
				t.Errorf("greeting = %q, want %q", cfg.greeting, tt.wantGreeting)
			}
			if cfg.reverse != tt.wantReverse {
				t.Errorf("reverse = %t, want %t", cfg.reverse, tt.wantReverse)
			}
		})
	}
}

func TestGenerateGreeting(t *testing.T) {
	tests := []struct {
		testName     string
		name         string
		greeting     string
		reverse      bool
		wantGreeting string
	}{
		{
			testName:     "normal",
			name:         "Dimitri",
			greeting:     "Hello",
			reverse:      false,
			wantGreeting: "Hello, Dimitri!",
		}, {
			testName:     "reverse",
			name:         "World",
			greeting:     "Hi",
			reverse:      true,
			wantGreeting: "World, Hi!",
		},
	}

	for _, tt := range tests {
		t.Run(tt.testName, func(t *testing.T) {
			formatted := generateGreeting(&config{
				name:     tt.name,
				greeting: tt.greeting,
				reverse:  tt.reverse,
			})

			if formatted != tt.wantGreeting {
				t.Errorf("greeting = %q, want %q", formatted, tt.wantGreeting)
			}
		})
	}
}
