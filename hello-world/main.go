package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	defaultName     = "World"
	defaultGreeting = "Hello"
	defaultReverse  = false
	nameUsage       = "your name"
	greetingUsage   = "preferred greeting"
	reverseUsage    = "first name then greeting"
)

type config struct {
	name     string
	greeting string
	reverse  bool
}

func parseFlagsFromArgs(args []string, output io.Writer) (*config, error) {
	fs := flag.NewFlagSet("hello", flag.ExitOnError)
	fs.SetOutput(output)

	cfg := &config{}
	fs.StringVar(&cfg.name, "name", defaultName, nameUsage)
	fs.StringVar(&cfg.name, "n", defaultName, nameUsage)
	fs.StringVar(&cfg.greeting, "greeting", defaultGreeting, greetingUsage)
	fs.StringVar(&cfg.greeting, "g", defaultGreeting, greetingUsage)
	fs.BoolVar(&cfg.reverse, "reverse", defaultReverse, reverseUsage)
	fs.BoolVar(&cfg.reverse, "r", defaultReverse, reverseUsage)

	err := fs.Parse(args)
	if err != nil {
		return nil, err
	}

	positionalArgs := fs.Args()
	if cfg.name == defaultName && len(positionalArgs) > 0 {
		cfg.name = positionalArgs[0]
	}

	return cfg, nil
}

func generateGreeting(cfg *config) string {
	if cfg.reverse {
		return fmt.Sprintf("%s, %s!", cfg.name, cfg.greeting)
	}
	return fmt.Sprintf("%s, %s!", cfg.greeting, cfg.name)
}

func main() {
	cfg, err := parseFlagsFromArgs(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(generateGreeting(cfg))
}
