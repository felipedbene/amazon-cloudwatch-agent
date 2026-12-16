// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

package cmdutil

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func keys(m map[string]interface{}) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
