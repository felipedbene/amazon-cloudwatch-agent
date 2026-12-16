// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

package cmdutil

import (
	"errors"
	"fmt"
	"log"
	"sort"
	"strings"
)

// haikuUnsupportedInputs are the metrics_collected inputs that cannot work on
// Haiku yet. All but the last two read host counters through gopsutil, which
// has no Haiku backend: every copy in the build resolves to its
// *_fallback.go, so cpu, mem, disk, diskio, net, netstat and swap log
// "not implemented yet" every interval, procstat (gopsutil's process package)
// finds no process, and processes publishes 0/0, which is wrong rather than
// missing. ethtool and nvidia_gpu need Linux interfaces that Haiku does not
// have. Haiku-Graviton#1205 tracks the gopsutil backend; until
// then DeBeOS host metrics come from debeos-cloudwatch (namespace DeBeOS/Host).
var haikuUnsupportedInputs = map[string]bool{
	"cpu":        true,
	"disk":       true,
	"diskio":     true,
	"mem":        true,
	"net":        true,
	"netstat":    true,
	"processes":  true,
	"procstat":   true,
	"swap":       true,
	"ethtool":    true,
	"nvidia_gpu": true,
}

// ErrHaikuNothingToRun is returned when the haiku drop leaves a configuration
// with nothing for the agent to run: no metrics input, no logs and no traces.
// Translating it anyway gives an empty TOML and no YAML, and the agent exits at
// once on that, so a started agent would be restarted for ever.
var ErrHaikuNothingToRun = errors.New("haiku: nothing is left to run")

// haikuTarget reports whether the config is for haiku: the translator runs on
// haiku (goos), or the -os flag asks for haiku (requestedOs), as when a haiku
// config is translated on Linux. The translator context maps haiku to linux for
// its rules (config.ToValidOs), so the flag is passed in as given.
func haikuTarget(goos, requestedOs string) bool {
	return goos == "haiku" || strings.EqualFold(requestedOs, "haiku")
}

// dropUnsupportedHostMetrics removes the inputs in haikuUnsupportedInputs from
// metrics.metrics_collected when goos is haiku, and logs one line per input so
// the operator sees why a configured metric never arrives. Other inputs
// (statsd, collectd, otlp, ...) are kept. If no input is left, the whole
// metrics section is removed, so the agent starts no metrics pipeline, exactly
// as for a logs-only config. It returns the dropped input names, sorted. On
// any other OS it changes nothing.
func dropUnsupportedHostMetrics(jsonConfig map[string]interface{}, goos string) []string {
	if goos != "haiku" || jsonConfig == nil {
		return nil
	}
	metrics, ok := jsonConfig["metrics"].(map[string]interface{})
	if !ok {
		return nil
	}
	collected, ok := metrics["metrics_collected"].(map[string]interface{})
	if !ok {
		return nil
	}
	var dropped []string
	for name := range collected {
		if haikuUnsupportedInputs[name] {
			dropped = append(dropped, name)
		}
	}
	sort.Strings(dropped)
	for _, name := range dropped {
		delete(collected, name)
		log.Printf("I! metrics_collected.%s is not supported on haiku yet (no gopsutil backend, "+
			"Haiku-Graviton#1205); dropped from the config. DeBeOS host metrics come from "+
			"debeos-cloudwatch (namespace DeBeOS/Host).", name)
	}
	if len(dropped) > 0 && len(collected) == 0 {
		delete(jsonConfig, "metrics")
		log.Printf("I! no supported metrics input is left on haiku; the agent runs without " +
			"a metrics pipeline (logs, if configured, are unaffected).")
	}
	return dropped
}

// haikuCheckSomethingToRun returns ErrHaikuNothingToRun, wrapped with the
// dropped inputs and what to do, when the drop (dropped is what
// dropUnsupportedHostMetrics returned) left nothing for the agent to run: no
// metrics section, no logs (logs.logs_collected or logs.metrics_collected), no
// traces (traces.traces_collected) and no OTel YAML in the input directory
// (foundYAML). Upstream's default configuration (-c default: mem and disk only)
// is such a config. A config that was empty before the drop is not this
// check's business: upstream handles it as it always has.
func haikuCheckSomethingToRun(jsonConfig map[string]interface{}, dropped []string, foundYAML bool) error {
	if len(dropped) == 0 || foundYAML {
		return nil
	}
	if _, ok := jsonConfig["metrics"]; ok {
		return nil
	}
	if nonEmptyChild(jsonConfig, "logs", "logs_collected") ||
		nonEmptyChild(jsonConfig, "logs", "metrics_collected") ||
		nonEmptyChild(jsonConfig, "traces", "traces_collected") {
		return nil
	}
	return fmt.Errorf("%w: the configuration's only metrics inputs %v are not supported on haiku yet "+
		"(no gopsutil backend, Haiku-Graviton#1205), and it has no logs or traces. Configure "+
		"logs.logs_collected, or a statsd or collectd input; DeBeOS host metrics come from "+
		"debeos-cloudwatch (namespace DeBeOS/Host)", ErrHaikuNothingToRun, dropped)
}

func nonEmptyChild(jsonConfig map[string]interface{}, section, key string) bool {
	sec, ok := jsonConfig[section].(map[string]interface{})
	if !ok {
		return false
	}
	child, ok := sec[key].(map[string]interface{})
	return ok && len(child) > 0
}

// haikuDroppedSummary is the one-line summary printed to stdout, which the ctl
// script shows to the operator (and AmazonCloudWatch-ManageAgent output).
func haikuDroppedSummary(dropped []string) string {
	if len(dropped) == 0 {
		return ""
	}
	return fmt.Sprintf("haiku: host metric inputs not supported yet, dropped: %v (Haiku-Graviton#1205)", dropped)
}
