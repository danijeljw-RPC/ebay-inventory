package schema

import (
	"fmt"
	"strings"
	"time"
)

// ValidationError describes a single schema validation failure.
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("field %q: %s", e.Field, e.Message)
}

// Validate checks a ListingRoot for required fields and valid enum values.
// Returns a slice of ValidationErrors — empty slice means valid.
func Validate(r *ListingRoot) []ValidationError {
	if r == nil {
		return []ValidationError{{Field: "(root)", Message: "document is nil"}}
	}

	var errs []ValidationError

	// Schema version
	if r.SchemaVersion != CurrentSchemaVersion {
		errs = append(errs, ValidationError{
			Field:   "schemaVersion",
			Message: fmt.Sprintf("expected %d, got %d", CurrentSchemaVersion, r.SchemaVersion),
		})
	}

	// capturedAt must be valid RFC3339
	if r.CapturedAt == "" {
		errs = append(errs, ValidationError{Field: "capturedAt", Message: "required"})
	} else if _, err := time.Parse(time.RFC3339, r.CapturedAt); err != nil {
		errs = append(errs, ValidationError{Field: "capturedAt", Message: "must be valid RFC3339: " + err.Error()})
	}

	// Tool fields
	if r.Tool.Name == "" {
		errs = append(errs, ValidationError{Field: "tool.name", Message: "required"})
	}
	if r.Tool.Version == "" {
		errs = append(errs, ValidationError{Field: "tool.version", Message: "required"})
	}
	if r.Tool.Platform == "" {
		errs = append(errs, ValidationError{Field: "tool.platform", Message: "required"})
	}

	// Machine fields
	if r.Machine.Manufacturer == "" {
		errs = append(errs, ValidationError{Field: "machine.manufacturer", Message: "required"})
	}
	if r.Machine.Model == "" {
		errs = append(errs, ValidationError{Field: "machine.model", Message: "required"})
	}
	if r.Machine.SystemSKUNumber == "" {
		errs = append(errs, ValidationError{Field: "machine.systemSKUNumber", Message: "required"})
	}
	if r.Machine.Serial == "" {
		errs = append(errs, ValidationError{Field: "machine.serial", Message: "required"})
	}
	if r.Machine.SKUSource == "" {
		errs = append(errs, ValidationError{Field: "machine.skuSource", Message: "required"})
	} else if !isValidSKUSource(r.Machine.SKUSource) {
		errs = append(errs, ValidationError{
			Field:   "machine.skuSource",
			Message: fmt.Sprintf("invalid value %q", r.Machine.SKUSource),
		})
	}

	// Hardware — CPU required fields
	if r.Hardware.CPU.Name == "" {
		errs = append(errs, ValidationError{Field: "hardware.cpu.name", Message: "required"})
	}
	if r.Hardware.CPU.Cores <= 0 {
		errs = append(errs, ValidationError{Field: "hardware.cpu.cores", Message: "must be > 0"})
	}
	if r.Hardware.CPU.Threads <= 0 {
		errs = append(errs, ValidationError{Field: "hardware.cpu.threads", Message: "must be > 0"})
	}

	// Hardware — RAM required fields
	if r.Hardware.RAM.TotalGiB <= 0 {
		errs = append(errs, ValidationError{Field: "hardware.ram.totalGiB", Message: "must be > 0"})
	}
	if r.Hardware.RAM.ReadableGB <= 0 {
		errs = append(errs, ValidationError{Field: "hardware.ram.readableGB", Message: "must be > 0"})
	}

	// Hardware — Storage disk busType validation
	for i, disk := range r.Hardware.Storage.Disks {
		if !isValidBusType(disk.BusType) {
			errs = append(errs, ValidationError{
				Field:   fmt.Sprintf("hardware.storage.disks[%d].busType", i),
				Message: fmt.Sprintf("invalid value %q", disk.BusType),
			})
		}
	}

	// OS required
	if r.OS.Product == "" {
		errs = append(errs, ValidationError{Field: "os.product", Message: "required"})
	}

	// WWAN required fields
	if r.WWAN.Confidence == "" {
		errs = append(errs, ValidationError{Field: "wwan.wwanConfidence", Message: "required"})
	} else if !isValidWWANConfidence(r.WWAN.Confidence) {
		errs = append(errs, ValidationError{
			Field:   "wwan.wwanConfidence",
			Message: fmt.Sprintf("invalid value %q", r.WWAN.Confidence),
		})
	}

	// wwanDevices must not be null (may be empty array)
	if r.WWAN.Devices == nil {
		errs = append(errs, ValidationError{
			Field:   "wwan.wwanDevices",
			Message: "must be an array (use empty array [], not null)",
		})
	}

	// Per-device confidence validation
	for i, dev := range r.WWAN.Devices {
		if dev.DeviceID == "" {
			errs = append(errs, ValidationError{
				Field:   fmt.Sprintf("wwan.wwanDevices[%d].deviceId", i),
				Message: "required",
			})
		}
		if dev.Name == "" {
			errs = append(errs, ValidationError{
				Field:   fmt.Sprintf("wwan.wwanDevices[%d].name", i),
				Message: "required",
			})
		}
		if !isValidWWANConfidence(dev.ConfidenceLevel) {
			errs = append(errs, ValidationError{
				Field:   fmt.Sprintf("wwan.wwanDevices[%d].confidenceLevel", i),
				Message: fmt.Sprintf("invalid value %q", dev.ConfidenceLevel),
			})
		}
		if dev.DetectionMethod == "" {
			errs = append(errs, ValidationError{
				Field:   fmt.Sprintf("wwan.wwanDevices[%d].detectionMethod", i),
				Message: "required",
			})
		}
	}

	// Condition required fields
	if r.Condition.Grade == "" {
		errs = append(errs, ValidationError{Field: "condition.grade", Message: "required"})
	} else if !isValidConditionGrade(r.Condition.Grade) {
		errs = append(errs, ValidationError{
			Field:   "condition.grade",
			Message: fmt.Sprintf("invalid value %q", r.Condition.Grade),
		})
	}

	// Validate each condition part
	partFields := map[string]ConditionGrade{
		"condition.parts.lid":      r.Condition.Parts.Lid,
		"condition.parts.back":     r.Condition.Parts.Back,
		"condition.parts.sides":    r.Condition.Parts.Sides,
		"condition.parts.keyboard": r.Condition.Parts.Keyboard,
		"condition.parts.trackpad": r.Condition.Parts.Trackpad,
		"condition.parts.screen":   r.Condition.Parts.Screen,
	}
	for field, grade := range partFields {
		if grade == "" {
			errs = append(errs, ValidationError{Field: field, Message: "required"})
		} else if !isValidConditionGrade(grade) {
			errs = append(errs, ValidationError{
				Field:   field,
				Message: fmt.Sprintf("invalid value %q", grade),
			})
		}
	}

	// If capturedAt is set in condition, validate it
	if r.Condition.CapturedAt != "" {
		if _, err := time.Parse(time.RFC3339, r.Condition.CapturedAt); err != nil {
			errs = append(errs, ValidationError{
				Field:   "condition.capturedAt",
				Message: "must be valid RFC3339: " + err.Error(),
			})
		}
	}

	return errs
}

// ValidationErrorSummary returns a single string summarizing all errors.
func ValidationErrorSummary(errs []ValidationError) string {
	if len(errs) == 0 {
		return ""
	}
	msgs := make([]string, len(errs))
	for i, e := range errs {
		msgs[i] = e.Error()
	}
	return strings.Join(msgs, "\n")
}

// ---------------------------------------------------------------------------
// Enum validators
// ---------------------------------------------------------------------------

func isValidSKUSource(s SKUSource) bool {
	switch s {
	case SKUSourceComputerSystem, SKUSourceComputerSystemProduct, SKUSourceComputerSystemVersion,
		SKUSourceBaseBoard, SKUSourceLegacyTXTParse, SKUSourceUnknown:
		return true
	}
	return false
}

func isValidBusType(b BusType) bool {
	switch b {
	case BusTypeNVMe, BusTypeSATA, BusTypeHDD, BusTypeUSB, BusTypeUnknown:
		return true
	}
	return false
}

func isValidConditionGrade(g ConditionGrade) bool {
	switch g {
	case ConditionGradeExcellent, ConditionGradeVeryGood, ConditionGradeGood,
		ConditionGradeFair, ConditionGradeForParts:
		return true
	}
	return false
}

func isValidWWANConfidence(c WWANConfidence) bool {
	switch c {
	case WWANConfirmed, WWANLikely, WWANPossible, WWANUnknown, WWANAbsent:
		return true
	}
	return false
}
