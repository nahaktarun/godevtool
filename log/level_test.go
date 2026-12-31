package log

import (
	"encoding/json"
	"flag"
	"testing"
)

func TestParseLevel(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  Level
	}{
		{"debug", LevelDebug},
		{"INFO", LevelInfo},
		{"warn", LevelWarn},
		{" \tWaRnInG\n", LevelWarn},
		{"eRrOr", LevelError},
	} {
		got, err := ParseLevel(tc.input)
		if err != nil || got != tc.want {
			t.Errorf("ParseLevel(%q) = %v, %v; want %v, nil", tc.input, got, err, tc.want)
		}
	}

	for _, input := range []string{"", " \t", "trace", "1", "warn ing", "errors"} {
		if _, err := ParseLevel(input); err == nil {
			t.Errorf("ParseLevel(%q) succeeded", input)
		}
	}
}

func TestLevelTextRoundTrip(t *testing.T) {
	for _, level := range []Level{LevelDebug, LevelInfo, LevelWarn, LevelError} {
		text, err := level.MarshalText()
		if err != nil || string(text) != level.String() {
			t.Fatalf("MarshalText(%v) = %q, %v", level, text, err)
		}
		var got Level
		if err := got.UnmarshalText(text); err != nil || got != level {
			t.Errorf("UnmarshalText(%q) = %v, %v; want %v, nil", text, got, err, level)
		}
	}
	for _, level := range []Level{-1, LevelError + 1} {
		if _, err := level.MarshalText(); err == nil {
			t.Errorf("marshaled invalid level %d", level)
		}
	}
}

func TestLevelTextFlag(t *testing.T) {
	var level Level
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.TextVar(&level, "log-level", LevelInfo, "minimum log level")
	if err := flags.Parse([]string{"-log-level=warning"}); err != nil || level != LevelWarn {
		t.Fatalf("parsed level = %v, error = %v", level, err)
	}
	if err := flags.Set("log-level", "invalid"); err == nil || level != LevelWarn {
		t.Errorf("invalid flag should return an error and preserve WARN; got %v, %v", level, err)
	}
}

func TestLevelJSON(t *testing.T) {
	var cfg struct {
		Level Level `json:"level"`
	}
	if err := json.Unmarshal([]byte(`{"level":"warning"}`), &cfg); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(cfg)
	if err != nil || string(data) != `{"level":"WARN"}` {
		t.Errorf("marshaled config = %s, %v", data, err)
	}
}
