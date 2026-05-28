package schema_test

import (
	"testing"
	"time"

	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validRoot returns a minimal valid ListingRoot for use as a test baseline.
func validRoot() *schema.ListingRoot {
	now := time.Now().UTC().Format(time.RFC3339)
	trueVal := true
	return &schema.ListingRoot{
		SchemaVersion: schema.CurrentSchemaVersion,
		CapturedAt:    now,
		Tool: schema.ToolInfo{
			Name:     "inventory",
			Version:  "0.1.0",
			Platform: "windows/amd64",
		},
		Machine: schema.MachineInfo{
			Manufacturer:    "Lenovo",
			Model:           "ThinkPad T580",
			SystemSKUNumber: "20L9001MUS",
			Serial:          "PF26X6RQ",
			SKUSource:       schema.SKUSourceComputerSystem,
		},
		Hardware: schema.Hardware{
			CPU: schema.CPUInfo{Name: "Intel Core i7-8550U", Cores: 4, Threads: 8, MaxClockMHz: 4000},
			RAM: schema.RAMInfo{TotalGiB: 15.89, ReadableGB: 16, ModuleCount: 2},
			Storage: schema.StorageInfo{
				Disks: []schema.DiskInfo{
					{Index: 0, Model: "Samsung NVMe", SizeGiB: 476.94, SizeGB: 512, BusType: schema.BusTypeNVMe, IsSystem: true},
				},
			},
		},
		OS: schema.OSInfo{Product: "Windows 10 Pro"},
		WWAN: schema.WWANInfo{
			CapableChassisKnown: &trueVal,
			ModemDetected:       false,
			Confidence:          schema.WWANAbsent,
			Devices:             []schema.WWANDevice{},
		},
		Condition: schema.Condition{
			Grade: schema.ConditionGradeGood,
			Parts: schema.ConditionParts{
				Lid:      schema.ConditionGradeGood,
				Back:     schema.ConditionGradeGood,
				Sides:    schema.ConditionGradeVeryGood,
				Keyboard: schema.ConditionGradeGood,
				Trackpad: schema.ConditionGradeVeryGood,
				Screen:   schema.ConditionGradeExcellent,
			},
		},
	}
}

func TestValidate_ValidDocument(t *testing.T) {
	r := validRoot()
	errs := schema.Validate(r)
	assert.Empty(t, errs, "valid document should produce no errors: %s", schema.ValidationErrorSummary(errs))
}

func TestValidate_NilDocument(t *testing.T) {
	errs := schema.Validate(nil)
	require.NotEmpty(t, errs)
	assert.Equal(t, "(root)", errs[0].Field)
}

func TestValidate_WrongSchemaVersion(t *testing.T) {
	r := validRoot()
	r.SchemaVersion = 99
	errs := schema.Validate(r)
	require.NotEmpty(t, errs)
	fieldNames := extractFields(errs)
	assert.Contains(t, fieldNames, "schemaVersion")
}

func TestValidate_MissingCapturedAt(t *testing.T) {
	r := validRoot()
	r.CapturedAt = ""
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "capturedAt")
}

func TestValidate_InvalidCapturedAt(t *testing.T) {
	r := validRoot()
	r.CapturedAt = "not-a-date"
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "capturedAt")
}

func TestValidate_MissingMachineFields(t *testing.T) {
	r := validRoot()
	r.Machine.Manufacturer = ""
	r.Machine.Serial = ""
	errs := schema.Validate(r)
	fields := extractFields(errs)
	assert.Contains(t, fields, "machine.manufacturer")
	assert.Contains(t, fields, "machine.serial")
}

func TestValidate_InvalidSKUSource(t *testing.T) {
	r := validRoot()
	r.Machine.SKUSource = "made-up-source"
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "machine.skuSource")
}

func TestValidate_InvalidBusType(t *testing.T) {
	r := validRoot()
	r.Hardware.Storage.Disks[0].BusType = "Floppy"
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "hardware.storage.disks[0].busType")
}

func TestValidate_AllBusTypes(t *testing.T) {
	validTypes := []schema.BusType{
		schema.BusTypeNVMe,
		schema.BusTypeSATA,
		schema.BusTypeHDD,
		schema.BusTypeUSB,
		schema.BusTypeUnknown,
	}
	for _, bt := range validTypes {
		r := validRoot()
		r.Hardware.Storage.Disks[0].BusType = bt
		errs := schema.Validate(r)
		// Should not produce busType error for valid values
		for _, e := range errs {
			if e.Field == "hardware.storage.disks[0].busType" {
				t.Errorf("BusType %q should be valid but got error: %s", bt, e.Message)
			}
		}
	}
}

func TestValidate_InvalidWWANConfidence(t *testing.T) {
	r := validRoot()
	r.WWAN.Confidence = "maybe"
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "wwan.wwanConfidence")
}

func TestValidate_WWANDevicesNull(t *testing.T) {
	r := validRoot()
	r.WWAN.Devices = nil
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "wwan.wwanDevices")
}

func TestValidate_WWANDevicesMissingFields(t *testing.T) {
	r := validRoot()
	r.WWAN.Confidence = schema.WWANConfirmed
	r.WWAN.Devices = []schema.WWANDevice{
		{
			DeviceID:        "",
			Name:            "",
			ConfidenceLevel: "invalid",
			DetectionMethod: "",
		},
	}
	errs := schema.Validate(r)
	fields := extractFields(errs)
	assert.Contains(t, fields, "wwan.wwanDevices[0].deviceId")
	assert.Contains(t, fields, "wwan.wwanDevices[0].name")
	assert.Contains(t, fields, "wwan.wwanDevices[0].confidenceLevel")
	assert.Contains(t, fields, "wwan.wwanDevices[0].detectionMethod")
}

func TestValidate_InvalidConditionGrade(t *testing.T) {
	r := validRoot()
	r.Condition.Grade = "Mint"
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "condition.grade")
}

func TestValidate_AllConditionGrades(t *testing.T) {
	valid := []schema.ConditionGrade{
		schema.ConditionGradeExcellent,
		schema.ConditionGradeVeryGood,
		schema.ConditionGradeGood,
		schema.ConditionGradeFair,
		schema.ConditionGradeForParts,
	}
	for _, g := range valid {
		r := validRoot()
		r.Condition.Grade = g
		r.Condition.Parts.Lid = g
		r.Condition.Parts.Back = g
		r.Condition.Parts.Sides = g
		r.Condition.Parts.Keyboard = g
		r.Condition.Parts.Trackpad = g
		r.Condition.Parts.Screen = g
		errs := schema.Validate(r)
		for _, e := range errs {
			if e.Field == "condition.grade" {
				t.Errorf("ConditionGrade %q should be valid but got error: %s", g, e.Message)
			}
		}
	}
}

func TestValidate_MissingConditionParts(t *testing.T) {
	r := validRoot()
	r.Condition.Parts.Lid = ""
	r.Condition.Parts.Screen = ""
	errs := schema.Validate(r)
	fields := extractFields(errs)
	assert.Contains(t, fields, "condition.parts.lid")
	assert.Contains(t, fields, "condition.parts.screen")
}

func TestValidate_InvalidConditionCapturedAt(t *testing.T) {
	r := validRoot()
	r.Condition.CapturedAt = "2026-13-40" // invalid
	errs := schema.Validate(r)
	assert.Contains(t, extractFields(errs), "condition.capturedAt")
}

func TestConditionGradeScore(t *testing.T) {
	tests := []struct {
		grade    schema.ConditionGrade
		expected int
	}{
		{schema.ConditionGradeExcellent, 5},
		{schema.ConditionGradeVeryGood, 4},
		{schema.ConditionGradeGood, 3},
		{schema.ConditionGradeFair, 2},
		{schema.ConditionGradeForParts, 1},
		{"Unknown", 0},
	}
	for _, tt := range tests {
		score := schema.ConditionGradeScore(tt.grade)
		assert.Equal(t, tt.expected, score, "grade %q", tt.grade)
	}
}

// extractFields returns just the field names from a slice of ValidationErrors.
func extractFields(errs []schema.ValidationError) []string {
	fields := make([]string, len(errs))
	for i, e := range errs {
		fields[i] = e.Field
	}
	return fields
}
