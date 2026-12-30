package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"runtime/debug"

	tea "charm.land/bubbletea/v2"

	"lightlaunchpad/internal/android"
	"lightlaunchpad/internal/ui"
	"lightlaunchpad/internal/version"
)

func setupLogging(path string) (*os.File, error) {
	log.SetOutput(io.Discard)
	if path == "" {
		return nil, nil
	}
	return tea.LogToFile(path, "llp")
}

func main() {
	os.Exit(run(func(dir, home string) error {
		_, err := tea.NewProgram(ui.New(dir, home)).Run()
		return err
	}))
}

func run(program func(dir, home string) error) (exitCode int) {
	var logFile *os.File
	defer func() {
		recovered := recover()
		if recovered != nil {
			reportPanic(recovered, logFile, os.Stderr)
			exitCode = 1
		}
		if logFile != nil {
			_ = logFile.Close()
		}
	}()

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad: resolve working directory:", err)
		return 1
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	f, err := setupLogging(os.Getenv("LLP_DEBUG"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad: debug log:", err)
	} else if f != nil {
		logFile = f
		logStartup(dir, home)
	}

	if err := program(dir, home); err != nil {
		fmt.Fprintln(os.Stderr, "lightlaunchpad:", err)
		return 1
	}
	return 0
}

func logStartup(dir, home string) {
	report := android.Detect(dir, home, android.OSEnv())
	log.Printf("starting in %s", dir)
	log.Printf("version: %s", version.Label())
	log.Printf("os: %s/%s", runtime.GOOS, runtime.GOARCH)
	log.Printf(
		"tools: gradlew=%q jdk=%q sdk=%q adb=%q emulator=%q",
		report.GradlewPath,
		report.JDKHome,
		report.SDKDir,
		report.AdbPath,
		report.EmulatorPath,
	)
}

func reportPanic(recovered any, logFile *os.File, stderr io.Writer) {
	if logFile != nil {
		log.Printf("panic: %v\n%s", recovered, debug.Stack())
		return
	}
	fmt.Fprintf(stderr, "lightlaunchpad: panic: %v\n%s", recovered, debug.Stack())
}
