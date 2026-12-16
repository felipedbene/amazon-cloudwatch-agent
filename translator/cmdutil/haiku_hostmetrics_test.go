// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

package cmdutil

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	translatorcontext "github.com/aws/amazon-cloudwatch-agent/translator/context"
)

func configFromJSON(t *testing.T, s string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(s), &m))
	return m
}

const mixedConfig = `{
  "agent": {"metrics_collection_interval": 60},
  "metrics": {
    "append_dimensions": {"InstanceId": "${aws:InstanceId}"},
    "metrics_collected": {
      "cpu": {"measurement": ["cpu_usage_active"]},
      "mem": {"measurement": ["mem_used_percent"]},
      "disk": {"measurement": ["used_percent"], "resources": ["*"]},
      "processes": {"measurement": ["running"]},
      "statsd": {"service_address": "127.0.0.1:8125"}
    }
  },
  "logs": {"logs_collected": {"files": {"collect_list": [{"file_path": "/var/log/syslog"}]}}}
}`

func TestDropUnsupportedHostMetricsHaikuKeepsStatsd(t *testing.T) {
	m := configFromJSON(t, mixedConfig)
	dropped := dropUnsupportedHostMetrics(m, "haiku")
	assert.Equal(t, []string{"cpu", "disk", "mem", "processes"}, dropped)
	metrics := m["metrics"].(map[string]interface{})
	collected := metrics["metrics_collected"].(map[string]interface{})
	assert.Equal(t, []string{"statsd"}, keys(collected))
	// Everything else in the config is untouched.
	assert.Contains(t, metrics, "append_dimensions")
	assert.Contains(t, m, "logs")
	assert.Contains(t, m, "agent")
}

func TestDropUnsupportedHostMetricsHaikuRemovesEmptyMetrics(t *testing.T) {
	m := configFromJSON(t, `{"metrics": {"metrics_collected": {"cpu": {}, "swap": {}, "netstat": {}}},
		"logs": {"logs_collected": {}}}`)
	dropped := dropUnsupportedHostMetrics(m, "haiku")
	assert.Equal(t, []string{"cpu", "netstat", "swap"}, dropped)
	assert.NotContains(t, m, "metrics")
	assert.Contains(t, m, "logs")
}

func TestDropUnsupportedHostMetricsOtherOSUnchanged(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		m := configFromJSON(t, mixedConfig)
		want := configFromJSON(t, mixedConfig)
		assert.Nil(t, dropUnsupportedHostMetrics(m, goos), goos)
		assert.Equal(t, want, m, goos)
	}
}

func TestDropUnsupportedHostMetricsNoMetricsSection(t *testing.T) {
	m := configFromJSON(t, `{"logs": {"logs_collected": {}}}`)
	assert.Nil(t, dropUnsupportedHostMetrics(m, "haiku"))
	assert.Equal(t, configFromJSON(t, `{"logs": {"logs_collected": {}}}`), m)
	assert.Nil(t, dropUnsupportedHostMetrics(nil, "haiku"))
}

func TestHaikuDroppedSummary(t *testing.T) {
	assert.Equal(t, "", haikuDroppedSummary(nil))
	assert.Equal(t, "haiku: host metric inputs not supported yet, dropped: [cpu mem] (Haiku-Graviton#1205)",
		haikuDroppedSummary([]string{"cpu", "mem"}))
}

// upstreamDefaultConfig is what `amazon-cloudwatch-agent-ctl -a start` with no
// config, or `-c default`, writes (tool/downloader, translator/config
// defaultConfig.go): mem and disk only.
const upstreamDefaultConfig = `{
  "agent": {"run_as_user": "root"},
  "metrics": {
    "append_dimensions": {"InstanceId": "${aws:InstanceId}"},
    "metrics_collected": {
      "disk": {"measurement": ["used_percent"], "resources": ["*"]},
      "mem": {"measurement": ["mem_used_percent"]}
    }
  }
}`

func TestHaikuCheckSomethingToRunDefaultConfigIsRefused(t *testing.T) {
	m := configFromJSON(t, upstreamDefaultConfig)
	dropped := dropUnsupportedHostMetrics(m, "haiku")
	err := haikuCheckSomethingToRun(m, dropped, false)
	require.Error(t, err)
	assert.True(t, errors.Is(err, ErrHaikuNothingToRun))
	assert.Contains(t, err.Error(), "[disk mem]")
	assert.Contains(t, err.Error(), "logs.logs_collected")
}

func TestHaikuCheckSomethingToRunKeepsRunnableConfigs(t *testing.T) {
	for name, cfg := range map[string]string{
		"statsd left":      mixedConfig,
		"files tailed":     `{"metrics": {"metrics_collected": {"cpu": {}}}, "logs": {"logs_collected": {"files": {"collect_list": [{"file_path": "/var/log/syslog"}]}}}}`,
		"emf":              `{"metrics": {"metrics_collected": {"mem": {}}}, "logs": {"metrics_collected": {"emf": {}}}}`,
		"traces":           `{"metrics": {"metrics_collected": {"mem": {}}}, "traces": {"traces_collected": {"xray": {}}}}`,
		"collectd left":    `{"metrics": {"metrics_collected": {"mem": {}, "collectd": {}}}}`,
		"nothing dropped":  `{"agent": {}}`,
		"no metrics input": `{"metrics": {"namespace": "x"}}`,
	} {
		m := configFromJSON(t, cfg)
		dropped := dropUnsupportedHostMetrics(m, "haiku")
		assert.NoError(t, haikuCheckSomethingToRun(m, dropped, false), name)
	}
	// Empty logs sections are not something to run.
	m := configFromJSON(t, `{"metrics": {"metrics_collected": {"mem": {}}}, "logs": {"logs_collected": {}}}`)
	assert.Error(t, haikuCheckSomethingToRun(m, dropUnsupportedHostMetrics(m, "haiku"), false))
	// An OTel YAML in the input directory is something to run.
	m = configFromJSON(t, upstreamDefaultConfig)
	assert.NoError(t, haikuCheckSomethingToRun(m, dropUnsupportedHostMetrics(m, "haiku"), true))
}

func TestHaikuTarget(t *testing.T) {
	assert.True(t, haikuTarget("haiku", ""))
	assert.True(t, haikuTarget("haiku", "linux"))
	assert.True(t, haikuTarget("linux", "haiku"))
	assert.True(t, haikuTarget("darwin", "Haiku"))
	assert.False(t, haikuTarget("linux", ""))
	assert.False(t, haikuTarget("linux", "linux"))
	assert.False(t, haikuTarget("windows", "windows"))
}

// The translator entry point, as config-translator calls it: a haiku config
// (-os haiku, so this runs on any GOOS) holding only upstream's default
// config fails, and one with logs goes through with the host inputs dropped.
func TestGenerateMergedJsonConfigMapHaiku(t *testing.T) {
	run := func(t *testing.T, cfg, requestedOs string) (map[string]interface{}, error) {
		t.Helper()
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "default.tmp"), []byte(cfg), 0o644))
		translatorcontext.ResetContext()
		t.Cleanup(translatorcontext.ResetContext)
		ctx := translatorcontext.CurrentContext()
		ctx.SetOs(requestedOs)
		ctx.SetInputJsonDirPath(dir)
		ctx.SetMultiConfig("default")
		return GenerateMergedJsonConfigMap(ctx)
	}

	_, err := run(t, upstreamDefaultConfig, "haiku")
	assert.True(t, errors.Is(err, ErrHaikuNothingToRun), "default config on haiku: %v", err)

	got, err := run(t, mixedConfig, "haiku")
	require.NoError(t, err)
	collected := got["metrics"].(map[string]interface{})["metrics_collected"].(map[string]interface{})
	assert.Equal(t, []string{"statsd"}, keys(collected))

	if runtime.GOOS == "haiku" {
		t.Skip("running on haiku: the linux case does not apply")
	}
	got, err = run(t, upstreamDefaultConfig, "linux")
	require.NoError(t, err, "linux keeps upstream's behaviour")
	collected = got["metrics"].(map[string]interface{})["metrics_collected"].(map[string]interface{})
	assert.ElementsMatch(t, []string{"disk", "mem"}, keys(collected))
}

func keys(m map[string]interface{}) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
