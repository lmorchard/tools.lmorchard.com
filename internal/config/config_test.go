package config

import (
	"flag"
	"os"
	"testing"
)

// newFlagSet declares the same keys Load does, so resolver tests exercise the
// real flag names rather than a parallel set that could drift.
func newFlagSet() *flag.FlagSet {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.String(keyLinkdingURL, "", "")
	fs.String(keyTag, defTag, "")
	fs.String(keyOutDir, defOutDir, "")
	fs.Bool(keyOffline, false, "")
	return fs
}

// Precedence is the whole contract: flag > env > .env > default.
func TestPrecedence(t *testing.T) {
	fs := newFlagSet()
	_ = fs.Parse([]string{"--linkding-tag", "from-flag"})

	r := NewResolver(fs, func(k string) (string, bool) {
		if k == EnvName(keyTag) {
			return "from-env", true
		}
		return "", false
	}, map[string]string{
		EnvName(keyTag):    "from-dotenv",
		EnvName(keyOutDir): "dotenv-out",
	}, nil)

	if got := r.String(keyTag); got != "from-flag" {
		t.Errorf("flag should win: got %q", got)
	}
	// out-dir: no flag, no env, so .env wins over the default.
	if got := r.String(keyOutDir); got != "dotenv-out" {
		t.Errorf(".env should beat default: got %q", got)
	}
	// linkding-url: nothing anywhere, so the flag default applies.
	if got := r.String(keyLinkdingURL); got != "" {
		t.Errorf("default expected: got %q", got)
	}
}

func TestEnvBeatsDotenv(t *testing.T) {
	fs := newFlagSet()
	_ = fs.Parse(nil)

	r := NewResolver(fs, func(k string) (string, bool) {
		return "from-env", k == EnvName(keyTag)
	}, map[string]string{EnvName(keyTag): "from-dotenv"}, nil)

	if got := r.String(keyTag); got != "from-env" {
		t.Errorf("env should beat .env: got %q", got)
	}
}

func TestBoolFromDotenv(t *testing.T) {
	fs := newFlagSet()
	_ = fs.Parse(nil)

	r := NewResolver(fs, nil, map[string]string{EnvName(keyOffline): "true"}, nil)
	if !r.Bool(keyOffline) {
		t.Error("offline should be true from .env")
	}
}

func TestBadBoolWarnsAndFallsBack(t *testing.T) {
	fs := newFlagSet()
	_ = fs.Parse(nil)

	var warned string
	r := NewResolver(fs, nil, map[string]string{EnvName(keyOffline): "yes-please"}, func(m string) { warned = m })
	if r.Bool(keyOffline) {
		t.Error("unparseable value should not enable offline")
	}
	if warned == "" {
		t.Error("expected a warning for an unparseable value")
	}
}

func TestLoadEnvParses(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/.env"
	body := "# comment\nexport TOOLS_A=one\nTOOLS_B=\"quoted value\"\nTOOLS_C='single'\n\nbad line\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := LoadEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"TOOLS_A": "one", "TOOLS_B": "quoted value", "TOOLS_C": "single"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %q want %q", k, got[k], v)
		}
	}
}

func TestLoadEnvMissingFileIsNotAnError(t *testing.T) {
	got, err := LoadEnv(t.TempDir() + "/nope.env")
	if err != nil {
		t.Fatalf("missing file should not error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty map, got %v", got)
	}
}

func TestEnvName(t *testing.T) {
	cases := map[string]string{
		"linkding-url": "TOOLS_LINKDING_URL",
		"out-dir":      "TOOLS_OUT_DIR",
		"env-file":     "TOOLS_ENV_FILE",
	}
	for in, want := range cases {
		if got := EnvName(in); got != want {
			t.Errorf("EnvName(%q) = %q want %q", in, got, want)
		}
	}
}
