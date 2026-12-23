package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

type capabilityObservation struct {
	Status   string `json:"status"`
	Evidence string `json:"evidence"`
}
type observations map[string]capabilityObservation
type detection struct {
	Source         string       `json:"source"`
	Capabilities   observations `json:"capabilities"`
	Recommendation string       `json:"recommendation"`
	Reason         string       `json:"reason"`
}

var capabilities = []string{"plugin", "skill_discovery", "skill_invocation", "hooks", "live_usage", "delegation"}

func recommend(seen observations, source string) (detection, error) {
	d := detection{Source: source, Capabilities: observations{}}
	for _, key := range capabilities {
		item, ok := seen[key]
		if !ok {
			item = capabilityObservation{"unverified", "No observation from this host."}
		}
		switch item.Status {
		case "supported", "unsupported", "unverified":
		default:
			return d, fmt.Errorf("invalid %s status", key)
		}
		if strings.TrimSpace(item.Evidence) == "" || len(item.Evidence) > 512 {
			return d, fmt.Errorf("provide short evidence for %s", key)
		}
		d.Capabilities[key] = item
	}
	for k := range seen {
		if _, ok := d.Capabilities[k]; !ok {
			return d, errors.New("unknown capability")
		}
	}
	switch {
	case d.Capabilities["plugin"].Status == "supported":
		d.Recommendation = pluginDelivery
		d.Reason = "Plugin loading confirmed. Check hooks and usage separately. Work locally unless delegation is confirmed."
	case d.Capabilities["skill_discovery"].Status == "supported" && d.Capabilities["skill_invocation"].Status == "supported":
		d.Recommendation = skillOnly
		d.Reason = "Standalone discovery and invocation confirmed. Plugin loading is unavailable or unverified."
	default:
		d.Reason = "No confirmed route. Check plugin loading or invoke a listed standalone skill in a fresh session."
	}
	return d, nil
}

// Accept observations from a non-Vibe host without running a different CLI.
// A failed isolated test is never evidence of an unsupported feature.
func detect(args []string, in io.Reader, out io.Writer) error {
	f := flag.NewFlagSet("detect", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	host := f.String("harness", "", "trusted executable")
	stdin := f.Bool("observations", false, "read verified observations on stdin")
	structured := f.Bool("json", false, "emit JSON")
	if f.Parse(args) != nil || f.NArg() != 0 || (*host != "") == *stdin {
		return errors.New("usage: omv detect (--harness EXECUTABLE | --observations) [--json]")
	}
	source := "reported local observations"
	seen := observations{}
	if *stdin {
		data, err := io.ReadAll(io.LimitReader(in, 8193))
		if err != nil || len(data) > 8192 || json.Unmarshal(data, &seen) != nil || seen == nil {
			return errors.New("invalid observations JSON (max 8 KiB)")
		}
	} else {
		d, err := probeCapabilities(*host)
		if err != nil {
			return err
		}
		return showDetection(d, *structured, out)
	}
	d, err := recommend(seen, source)
	if err != nil {
		return err
	}
	return showDetection(d, *structured, out)
}

func showDetection(d detection, structured bool, out io.Writer) error {
	if structured {
		return json.NewEncoder(out).Encode(d)
	}
	for _, key := range capabilities {
		item := d.Capabilities[key]
		fmt.Fprintf(out, "%s: %s (%s)\n", key, item.Status, item.Evidence)
	}
	fmt.Fprintln(out, d.Recommendation, d.Reason)
	return nil
}

func probeCapabilities(host string) (detection, error) {
	seen := observations{}
	source := "isolated loopback, synthetic model"
	var buf bytes.Buffer
	err := probe([]string{"--harness", host, "--json"}, &buf)
	var result struct {
		Checks map[string]string `json:"checks"`
	}
	if json.Unmarshal(buf.Bytes(), &result) != nil || result.Checks == nil {
		if err != nil {
			return detection{}, err
		}
		return detection{}, errors.New("missing probe results")
	}
	for key, check := range map[string]string{"plugin": "plugin", "skill_discovery": "standalone", "skill_invocation": "standalone", "hooks": "pre_agent", "live_usage": "resume_pressure"} {
		status := "unverified"
		if result.Checks[check] == "pass" {
			status = "supported"
		}
		seen[key] = capabilityObservation{status, "Loopback " + check + " = " + result.Checks[check]}
	}
	seen["delegation"] = capabilityObservation{"unverified", "Disabled in the isolated probe. Check actual host permissions and a completed read-only delegation."}
	return recommend(seen, source)
}
