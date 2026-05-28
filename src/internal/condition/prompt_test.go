package condition_test

import (
	"strings"
	"testing"

	"github.com/repasscloud/inventory/internal/condition"
	"github.com/repasscloud/inventory/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalculateOverallGrade_AllExcellent(t *testing.T) {
	parts := schema.ConditionParts{
		Lid:      schema.ConditionGradeExcellent,
		Back:     schema.ConditionGradeExcellent,
		Sides:    schema.ConditionGradeExcellent,
		Keyboard: schema.ConditionGradeExcellent,
		Trackpad: schema.ConditionGradeExcellent,
		Screen:   schema.ConditionGradeExcellent,
	}
	grade := condition.CalculateOverallGrade(parts)
	assert.Equal(t, schema.ConditionGradeExcellent, grade)
}

func TestCalculateOverallGrade_WorstPartWins(t *testing.T) {
	parts := schema.ConditionParts{
		Lid:      schema.ConditionGradeExcellent,
		Back:     schema.ConditionGradeVeryGood,
		Sides:    schema.ConditionGradeGood,
		Keyboard: schema.ConditionGradeExcellent,
		Trackpad: schema.ConditionGradeVeryGood,
		Screen:   schema.ConditionGradeFair, // Worst
	}
	grade := condition.CalculateOverallGrade(parts)
	assert.Equal(t, schema.ConditionGradeFair, grade,
		"overall grade should be the worst part (Fair)")
}

func TestCalculateOverallGrade_ForParts(t *testing.T) {
	parts := schema.ConditionParts{
		Lid:      schema.ConditionGradeGood,
		Back:     schema.ConditionGradeGood,
		Sides:    schema.ConditionGradeGood,
		Keyboard: schema.ConditionGradeGood,
		Trackpad: schema.ConditionGradeGood,
		Screen:   schema.ConditionGradeForParts, // Will drag everything down
	}
	grade := condition.CalculateOverallGrade(parts)
	assert.Equal(t, schema.ConditionGradeForParts, grade)
}

func TestPrompter_AllGood(t *testing.T) {
	// Simulate operator entering "G" for all 6 parts and empty note
	input := "G\nG\nG\nG\nG\nG\n\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "test-operator")

	cond, err := p.Prompt()
	require.NoError(t, err)
	require.NotNil(t, cond)

	assert.Equal(t, schema.ConditionGradeGood, cond.Grade)
	assert.Equal(t, schema.ConditionGradeGood, cond.Parts.Lid)
	assert.Equal(t, schema.ConditionGradeGood, cond.Parts.Screen)
	assert.False(t, cond.ForPartsNotWorking)
}

func TestPrompter_VeryGood(t *testing.T) {
	// "VG" for all parts
	input := "VG\nVG\nVG\nVG\nVG\nVG\n\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "test-operator")

	cond, err := p.Prompt()
	require.NoError(t, err)

	assert.Equal(t, schema.ConditionGradeVeryGood, cond.Grade)
}

func TestPrompter_MixedGrades(t *testing.T) {
	// Mix: E, VG, G, G, G, F — overall should be Fair
	input := "E\nVG\nG\nG\nG\nF\n\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "test-operator")

	cond, err := p.Prompt()
	require.NoError(t, err)

	assert.Equal(t, schema.ConditionGradeFair, cond.Grade)
}

func TestPrompter_WithNote(t *testing.T) {
	input := "G\nG\nG\nG\nG\nG\nMinor scuff on lid\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "test-operator")

	cond, err := p.Prompt()
	require.NoError(t, err)

	assert.Equal(t, "Minor scuff on lid", cond.Note)
}

func TestPrompter_InvalidThenValid(t *testing.T) {
	// First entry invalid "X", then valid "G"
	input := "X\nG\nG\nG\nG\nG\nG\n\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "test-operator")

	cond, err := p.Prompt()
	require.NoError(t, err)
	assert.Equal(t, schema.ConditionGradeGood, cond.Grade)
}

func TestPrompter_CapturedByRecorded(t *testing.T) {
	input := "E\nE\nE\nE\nE\nE\n\n"
	var out strings.Builder
	p := condition.NewPrompter(strings.NewReader(input), &out, "danijel")

	cond, err := p.Prompt()
	require.NoError(t, err)

	assert.Equal(t, "danijel", cond.CapturedBy)
}
