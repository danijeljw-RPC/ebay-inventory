package powershell_test

import (
	"errors"
	"testing"

	"github.com/repasscloud/inventory/internal/capture/powershell"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMockRunner_BasicResponse(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddResponse("Win32_Processor", `[{"Name":"Intel Core i7-8550U","NumberOfCores":4}]`)

	stdout, stderr, err := r.Run("Get-CimInstance Win32_Processor | ConvertTo-Json")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Intel Core i7-8550U")
}

func TestMockRunner_DefaultResponse(t *testing.T) {
	r := powershell.NewMockRunner()
	r.SetDefault(`[]`)

	stdout, _, err := r.Run("Some-Unknown-Script")
	require.NoError(t, err)
	assert.Equal(t, "[]", stdout)
}

func TestMockRunner_ErrorPattern(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddError("Win32_Battery", errors.New("WMI not available"))

	_, _, err := r.Run("Get-CimInstance Win32_Battery | ConvertTo-Json")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "WMI not available")
}

func TestMockRunner_WasCalled(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddResponse("Win32_Processor", `[]`)

	_, _, _ = r.Run("Get-CimInstance Win32_Processor | ConvertTo-Json")
	assert.True(t, r.WasCalled("Win32_Processor"))
	assert.False(t, r.WasCalled("Win32_NetworkAdapter"))
}

func TestMockRunner_CallCount(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddResponse("Win32_DiskDrive", `[]`)

	r.Run("Get-CimInstance Win32_DiskDrive | ConvertTo-Json")
	r.Run("Get-CimInstance Win32_DiskDrive | ConvertTo-Json")
	r.Run("Get-CimInstance Win32_DiskDrive | ConvertTo-Json")

	assert.Equal(t, 3, r.CallCount("Win32_DiskDrive"))
}

func TestMockRunner_FirstMatchWins(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddResponse("Processor", `[{"Name":"First"}]`)
	r.AddResponse("Win32_Processor", `[{"Name":"Second"}]`)

	stdout, _, _ := r.Run("Get-CimInstance Win32_Processor | ConvertTo-Json")
	// "Processor" matches first
	assert.Contains(t, stdout, "First")
}

func TestMockRunner_Reset(t *testing.T) {
	r := powershell.NewMockRunner()
	r.AddResponse("Win32_Processor", `[{"Name":"Test"}]`)
	r.Run("Win32_Processor")

	r.Reset()

	assert.Empty(t, r.Calls)
	stdout, _, _ := r.Run("Win32_Processor")
	assert.Equal(t, "[]", stdout) // default after reset
}

func TestNormalizeWMIRows_Array(t *testing.T) {
	input := `[{"Name":"Disk1","Size":500},{"Name":"Disk2","Size":1000}]`
	rows, err := powershell.NormalizeWMIRows([]byte(input))
	require.NoError(t, err)
	assert.Len(t, rows, 2)
	assert.Equal(t, "Disk1", rows[0]["Name"])
}

func TestNormalizeWMIRows_SingleObject(t *testing.T) {
	// PowerShell returns a bare object when exactly one result — must be normalized to array
	input := `{"Name":"OnlyDisk","Size":500}`
	rows, err := powershell.NormalizeWMIRows([]byte(input))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "OnlyDisk", rows[0]["Name"])
}

func TestNormalizeWMIRows_Empty(t *testing.T) {
	rows, err := powershell.NormalizeWMIRows([]byte(""))
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func TestNormalizeWMIRows_Null(t *testing.T) {
	rows, err := powershell.NormalizeWMIRows([]byte("null"))
	require.NoError(t, err)
	assert.Empty(t, rows)
}

func TestNormalizeWMIRows_WithBOM(t *testing.T) {
	// UTF-8 BOM prefix
	input := "\xEF\xBB\xBF" + `[{"Name":"BOMinput"}]`
	rows, err := powershell.NormalizeWMIRows([]byte(input))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "BOMinput", rows[0]["Name"])
}

func TestStringField(t *testing.T) {
	row := map[string]interface{}{
		"Name":     "  Intel Core  ",
		"Missing":  nil,
		"Absent":   nil,
	}
	assert.Equal(t, "Intel Core", powershell.StringField(row, "Name"))
	assert.Equal(t, "", powershell.StringField(row, "Missing"))
	assert.Equal(t, "", powershell.StringField(row, "NotPresent"))
}

func TestIntField(t *testing.T) {
	row := map[string]interface{}{
		"Cores":   float64(4),
		"Missing": nil,
	}
	assert.Equal(t, 4, powershell.IntField(row, "Cores"))
	assert.Equal(t, 0, powershell.IntField(row, "Missing"))
	assert.Equal(t, 0, powershell.IntField(row, "NotPresent"))
}

func TestMockRunner_QueryWMI_NormalizesResponse(t *testing.T) {
	r := powershell.NewMockRunner()
	// Single object response (not array) — should be normalized to one-element slice
	r.AddResponse("Win32_ComputerSystem", `{"Manufacturer":"Lenovo","SystemSKUNumber":"20L9001MUS"}`)

	rows, err := r.QueryWMI("Win32_ComputerSystem", nil, "", "")
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "Lenovo", rows[0]["Manufacturer"])
}
