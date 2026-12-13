package main

import (
	"bufio"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed payload
var files embed.FS

func main() {
	status := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	os.Exit(status)
}

func run(args []string, input io.Reader, output, errorOutput io.Writer) int {
	flags := flag.NewFlagSet("Nexora Installer", flag.ContinueOnError)
	flags.SetOutput(errorOutput)
	gameDir := flags.String("game-dir", "", "Install into this existing Minecraft game directory without prompting")
	showVersion := flags.Bool("version", false, "Show the embedded Nexora version")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintln(errorOutput, "Pass a game directory with -game-dir.")
		return 2
	}

	data, err := files.ReadFile("payload/nexora.jar")
	if err != nil {
		fmt.Fprintln(errorOutput, "This executable has no bundled Nexora mod. Use a packaged Nexora installer.")
		return 1
	}
	release, err := validateRelease(data)
	if err != nil {
		fmt.Fprintln(errorOutput, "Invalid bundled mod:", err)
		return 1
	}
	if *showVersion {
		fmt.Fprintln(output, release.Version)
		return 0
	}

	if *gameDir != "" {
		return installAndReport(*gameDir, data, release, output, errorOutput)
	}

	reader := bufio.NewReader(input)
	fmt.Fprintf(output, "Nexora Installer  |  %s\n\n", release.Version)
	fmt.Fprintf(output, "Close Minecraft. Use a Fabric %s profile with Loader %s or newer.\n", minecraftVersion, release.Loader)
	defaultDir := defaultGameDir()
	fmt.Fprintln(output, "Enter your Fabric profile's Game Directory. Type Q to cancel.")
	if defaultDir != "" {
		fmt.Fprintf(output, "Press Enter for the default [%s].\n", defaultDir)
	}
	fmt.Fprint(output, "> ")
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return 1
	}
	selected := strings.TrimSpace(line)
	if strings.EqualFold(selected, "Q") {
		return 0
	}
	if selected == "" {
		selected = defaultDir
	}
	if len(selected) >= 2 && selected[0] == '"' && selected[len(selected)-1] == '"' {
		selected = selected[1 : len(selected)-1]
	}
	status := installAndReport(selected, data, release, output, errorOutput)
	fmt.Fprint(output, "\nPress Enter to close. ")
	_, _ = reader.ReadString('\n')
	return status
}

func installAndReport(gameDir string, data []byte, release releaseMetadata, output, errorOutput io.Writer) int {
	message, err := install(gameDir, data, release)
	if err != nil {
		fmt.Fprintln(errorOutput, "Installation stopped:", err)
		return 1
	}
	fmt.Fprintln(output, message)
	return 0
}

func defaultGameDir() string {
	if runtime.GOOS == "windows" {
		if parent := os.Getenv("APPDATA"); parent != "" {
			return filepath.Join(parent, ".minecraft")
		}
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if runtime.GOOS == "darwin" {
		return filepath.Join(home, "Library", "Application Support", "minecraft")
	}
	return filepath.Join(home, ".minecraft")
}
