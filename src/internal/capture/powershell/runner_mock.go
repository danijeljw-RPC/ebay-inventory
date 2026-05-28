// Package powershell - MockRunner is in a file WITHOUT a Windows build tag
// so it compiles and is usable on all platforms (Linux, macOS, Windows).
package powershell

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MockRunner is a mock PowerShellRunner for use in tests.
// It matches script patterns to prerecorded responses.
//
// Usage:
//
//	runner := NewMockRunner()
//	runner.AddResponse("Win32_PnPEntity", `[{"Name":"Sierra Wireless EM7455","DeviceID":"USB\\VID_1199..."}]`)
//	runner.AddFixture("Win32_Processor", "../../testdata/fixtures/wmi/win32_processor_i7.json")
type MockRunner struct {
	// responses maps pattern substrings to response strings.
	// When Run() or QueryWMI() is called, the first matching pattern is used.
	responses []mockResponse

	// defaultResponse is returned when no pattern matches.
	defaultResponse string

	// errors maps pattern substrings to errors. Error is returned instead of response.
	errors []mockError

	// calls records all scripts that were invoked, for assertion in tests.
	Calls []string
}

type mockResponse struct {
	pattern  string
	response string
}

type mockError struct {
	pattern string
	err     error
}

// NewMockRunner creates a new empty MockRunner.
func NewMockRunner() *MockRunner {
	return &MockRunner{
		defaultResponse: "[]",
	}
}

// AddResponse registers a response string for scripts matching the given pattern substring.
// The first registered matching pattern wins.
func (m *MockRunner) AddResponse(pattern, response string) {
	m.responses = append(m.responses, mockResponse{pattern: pattern, response: response})
}

// AddFixture loads a JSON fixture file and registers it for the given pattern.
// fixturePath should be the absolute path to the JSON file.
func (m *MockRunner) AddFixture(pattern, fixturePath string) error {
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		return fmt.Errorf("load fixture %q: %w", fixturePath, err)
	}
	m.AddResponse(pattern, string(data))
	return nil
}

// AddFixtureRelative loads a fixture file relative to the given base directory.
func (m *MockRunner) AddFixtureRelative(pattern, baseDir, relPath string) error {
	return m.AddFixture(pattern, filepath.Join(baseDir, relPath))
}

// AddError registers an error to be returned for scripts matching the given pattern.
func (m *MockRunner) AddError(pattern string, err error) {
	m.errors = append(m.errors, mockError{pattern: pattern, err: err})
}

// SetDefault sets the default response for scripts that don't match any pattern.
func (m *MockRunner) SetDefault(response string) {
	m.defaultResponse = response
}

// Run records the call and returns the first matching response or error.
func (m *MockRunner) Run(script string) (string, string, error) {
	m.Calls = append(m.Calls, script)

	// Check errors first
	for _, e := range m.errors {
		if strings.Contains(script, e.pattern) {
			return "", "", e.err
		}
	}

	// Check responses
	for _, r := range m.responses {
		if strings.Contains(script, r.pattern) {
			return r.response, "", nil
		}
	}

	return m.defaultResponse, "", nil
}

// QueryWMI resolves WMI responses with exact class-name priority before falling
// back to script-level substring matching. Exact matching prevents prefix collisions
// such as "Win32_ComputerSystem" inadvertently matching "Win32_ComputerSystemProduct".
func (m *MockRunner) QueryWMI(class string, fields []string, where string, namespace string) ([]map[string]interface{}, error) {
	// Exact class-name error check first.
	for _, e := range m.errors {
		if e.pattern == class {
			m.Calls = append(m.Calls, class)
			return nil, e.err
		}
	}

	// Exact class-name response check — avoids prefix collision.
	for _, r := range m.responses {
		if r.pattern == class {
			m.Calls = append(m.Calls, class)
			return NormalizeWMIRows([]byte(r.response))
		}
	}

	// Fall back: build full script and use substring matching via Run.
	script := BuildWMIScript(class, fields, where, namespace)
	stdout, _, err := m.Run(script)
	if err != nil {
		return nil, err
	}
	return NormalizeWMIRows([]byte(stdout))
}

// RunAndParseJSON executes a script and unmarshals the JSON response.
func (m *MockRunner) RunAndParseJSON(script string, target interface{}) error {
	stdout, _, err := m.Run(script)
	if err != nil {
		return err
	}

	trimmed := strings.TrimSpace(stdout)
	if trimmed == "" || trimmed == "null" {
		return nil
	}

	if err := json.Unmarshal([]byte(trimmed), target); err != nil {
		return fmt.Errorf("mock: parse JSON: %w (script: %s)", err, script[:minInt(len(script), 60)])
	}
	return nil
}

// WasCalled returns true if any call to Run/QueryWMI contained the given pattern.
func (m *MockRunner) WasCalled(pattern string) bool {
	for _, c := range m.Calls {
		if strings.Contains(c, pattern) {
			return true
		}
	}
	return false
}

// CallCount returns the number of calls whose script contained the pattern.
func (m *MockRunner) CallCount(pattern string) int {
	count := 0
	for _, c := range m.Calls {
		if strings.Contains(c, pattern) {
			count++
		}
	}
	return count
}

// Reset clears all registered responses, errors, and call history.
func (m *MockRunner) Reset() {
	m.responses = nil
	m.errors = nil
	m.Calls = nil
	m.defaultResponse = "[]"
}
