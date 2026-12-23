package main

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Keep the optional loopback model out of the hook's dependency graph.
// The single-file installer and both archive formats carry the same test.
//
//go:embed scripts/harness_probe.py
var probeScript string

func probe(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("probe", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	exe := flags.String("harness", "", "trusted harness executable")
	structured := flags.Bool("json", false, "emit JSON")
	if flags.Parse(args) != nil || flags.NArg() != 0 || *exe == "" {
		return errors.New("usage: omv probe --harness EXECUTABLE [--json]")
	}
	host, err := exec.LookPath(*exe)
	if err != nil {
		return errors.New("cannot locate harness executable. Supply its absolute path")
	}
	host, err = filepath.Abs(host)
	if err != nil {
		return err
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		return errors.New("optional harness probe requires Python 3.9+. Installation and doctor work without Python")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, python, "-I", "-S", "-c", probeScript, self, host)
	if *structured {
		cmd.Args = append(cmd.Args, "--json")
	}
	cmd.Stdout = out
	cmd.WaitDelay = time.Second
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return errors.New("harness probe timed out. Compatibility unverified")
		}
		if cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 1 {
			return errors.New("harness compatibility not established. See individual probe results")
		}
		return fmt.Errorf("harness probe incomplete (%w). Check Python 3.9+, local loopback and CLI support", err)
	}
	return nil
}
