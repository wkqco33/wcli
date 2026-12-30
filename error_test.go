package wcli_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/internal/testutil"
)

func TestFlagError(t *testing.T) {
	t.Parallel()

	origErr := errors.New("invalid syntax")
	err := &wcli.FlagError{
		FlagName:    "timeout",
		CommandName: "run",
		Err:         origErr,
	}

	expectedStr := `command "run" flag --timeout: invalid syntax`
	testutil.AssertEqual(t, err.Error(), expectedStr)
	testutil.AssertErrorIs(t, err, origErr, "expected Unwrap to yield origErr")

	errNoCmd := &wcli.FlagError{
		FlagName: "port",
		Err:      origErr,
	}
	expectedNoCmdStr := `flag --port: invalid syntax`
	testutil.AssertEqual(t, errNoCmd.Error(), expectedNoCmdStr)
}

func TestValidationError(t *testing.T) {
	t.Parallel()

	origErr := fmt.Errorf("must be positive")
	err := &wcli.ValidationError{
		FlagName:    "port",
		CommandName: "start",
		Err:         origErr,
	}

	expectedStr := `command "start" flag --port validation failed: must be positive`
	testutil.AssertEqual(t, err.Error(), expectedStr)
	testutil.AssertErrorIs(t, err, origErr, "expected Unwrap to yield origErr")
}

func TestCommandError(t *testing.T) {
	t.Parallel()

	origErr := errors.New("timeout reached")
	err := &wcli.CommandError{
		CommandName: "build",
		Err:         origErr,
	}

	expectedStr := `command "build" execution error: timeout reached`
	testutil.AssertEqual(t, err.Error(), expectedStr)
	testutil.AssertErrorIs(t, err, origErr, "expected Unwrap to yield origErr")
}

func TestConfigError(t *testing.T) {
	t.Parallel()

	origErr := errors.New("key not found")
	err := &wcli.ConfigError{
		Path:       "config.yaml",
		ConfigType: "yaml",
		Key:        "db.port",
		Err:        origErr,
	}

	expectedStr := `config error (file "config.yaml", type "yaml", key "db.port"): key not found`
	testutil.AssertEqual(t, err.Error(), expectedStr)
	testutil.AssertErrorIs(t, err, origErr, "expected Unwrap to yield origErr")

	errSimple := &wcli.ConfigError{
		Err: origErr,
	}
	expectedSimpleStr := `config error: key not found`
	testutil.AssertEqual(t, errSimple.Error(), expectedSimpleStr)
}
