# hello-world

A simple command-line tool to greet users.

## Usage

```bash
hello-world [options] [name]
```

## Options

- `-n, --name <name>` - Your name (default: World)
- `-g, --greeting <text>` - Preferred greeting (default: Hello)
- `-r, --reverse` - Print name first, then greeting

## Examples

```bash
# Basic greeting
hello-world --name Dimitri
# => Hello, Dimitri!

# Custom greeting
hello-world -n Dimitri -g Hi
# => Hi, Dimitri!

# Reverse order
hello-world -n Dimitri -r
# => Dimitri, Hello!

# Name as positional argument
hello-world Dimitri
# => Hello, Dimitri!
```

## Build

```bash
go build
```
