// Package condition handles operator-entered machine condition grades and prompts.
package condition

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/repasscloud/inventory/internal/schema"
)

// gradeInputMap maps short user inputs to ConditionGrade values.
var gradeInputMap = map[string]schema.ConditionGrade{
	"e":        schema.ConditionGradeExcellent,
	"ex":       schema.ConditionGradeExcellent,
	"excellent": schema.ConditionGradeExcellent,
	"vg":       schema.ConditionGradeVeryGood,
	"verygood": schema.ConditionGradeVeryGood,
	"very good": schema.ConditionGradeVeryGood,
	"g":        schema.ConditionGradeGood,
	"good":     schema.ConditionGradeGood,
	"f":        schema.ConditionGradeFair,
	"fair":     schema.ConditionGradeFair,
	"fp":       schema.ConditionGradeForParts,
	"for parts": schema.ConditionGradeForParts,
	"forparts": schema.ConditionGradeForParts,
	"parts":    schema.ConditionGradeForParts,
}

// parts defines the order and labels for condition prompting.
var parts = []struct {
	field string
	label string
}{
	{"lid", "Lid (top cover)"},
	{"back", "Bottom cover"},
	{"sides", "Sides / edges"},
	{"keyboard", "Keyboard"},
	{"trackpad", "Trackpad"},
	{"screen", "Screen"},
}

// Prompter handles interactive condition input.
type Prompter struct {
	reader    *bufio.Reader
	writer    io.Writer
	operator  string
}

// NewPrompter creates a new Prompter that reads from in and writes to out.
func NewPrompter(in io.Reader, out io.Writer, operator string) *Prompter {
	return &Prompter{
		reader:   bufio.NewReader(in),
		writer:   out,
		operator: operator,
	}
}

// Prompt interactively collects condition grades for each part.
// Returns a completed Condition struct.
func (p *Prompter) Prompt() (*schema.Condition, error) {
	fmt.Fprintln(p.writer, "")
	fmt.Fprintln(p.writer, "=== Machine Condition Assessment ===")
	fmt.Fprintln(p.writer, "Enter a grade for each part:")
	fmt.Fprintln(p.writer, "  E = Excellent  VG = Very Good  G = Good  F = Fair  FP = For Parts")
	fmt.Fprintln(p.writer, "")

	cond := &schema.Condition{
		CapturedAt: time.Now().UTC().Format(time.RFC3339),
		CapturedBy: p.operator,
	}

	grades := make(map[string]schema.ConditionGrade)

	for _, part := range parts {
		grade, err := p.promptPart(part.label)
		if err != nil {
			return nil, fmt.Errorf("reading %s grade: %w", part.label, err)
		}
		grades[part.field] = grade
	}

	cond.Parts = schema.ConditionParts{
		Lid:      grades["lid"],
		Back:     grades["back"],
		Sides:    grades["sides"],
		Keyboard: grades["keyboard"],
		Trackpad: grades["trackpad"],
		Screen:   grades["screen"],
	}

	// Calculate overall grade
	cond.Grade = CalculateOverallGrade(cond.Parts)

	// Check for ForParts override
	if cond.Grade == schema.ConditionGradeForParts {
		cond.ForPartsNotWorking = true
	}

	// Optional note
	fmt.Fprintln(p.writer, "")
	fmt.Fprintln(p.writer, "Optional note (press Enter to skip):")
	note, err := p.readLine()
	if err != nil {
		return nil, err
	}
	cond.Note = strings.TrimSpace(note)

	// Show summary
	p.printSummary(cond)

	return cond, nil
}

// promptPart prompts for a single part grade and returns the parsed grade.
func (p *Prompter) promptPart(label string) (schema.ConditionGrade, error) {
	for {
		fmt.Fprintf(p.writer, "  %-20s [E/VG/G/F/FP]: ", label)
		input, err := p.readLine()
		if err != nil {
			return "", err
		}
		grade, ok := parseGrade(input)
		if ok {
			return grade, nil
		}
		fmt.Fprintf(p.writer, "  Invalid input %q. Please enter E, VG, G, F, or FP.\n", input)
	}
}

// readLine reads a line from the input, stripping the newline.
func (p *Prompter) readLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// parseGrade parses a user-entered grade string.
func parseGrade(input string) (schema.ConditionGrade, bool) {
	lower := strings.ToLower(strings.TrimSpace(input))
	grade, ok := gradeInputMap[lower]
	return grade, ok
}

// printSummary prints a condition summary table.
func (p *Prompter) printSummary(cond *schema.Condition) {
	fmt.Fprintln(p.writer, "")
	fmt.Fprintln(p.writer, "--- Condition Summary ---")
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Lid:", gradeDisplay(cond.Parts.Lid))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Back:", gradeDisplay(cond.Parts.Back))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Sides:", gradeDisplay(cond.Parts.Sides))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Keyboard:", gradeDisplay(cond.Parts.Keyboard))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Trackpad:", gradeDisplay(cond.Parts.Trackpad))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "Screen:", gradeDisplay(cond.Parts.Screen))
	fmt.Fprintf(p.writer, "  %-20s %s\n", "OVERALL:", gradeDisplay(cond.Grade))
	if cond.Note != "" {
		fmt.Fprintf(p.writer, "  Note: %s\n", cond.Note)
	}
}

// gradeDisplay returns the human-readable display name for a grade.
func gradeDisplay(g schema.ConditionGrade) string {
	switch g {
	case schema.ConditionGradeExcellent:
		return "Excellent"
	case schema.ConditionGradeVeryGood:
		return "Very Good"
	case schema.ConditionGradeGood:
		return "Good"
	case schema.ConditionGradeFair:
		return "Fair"
	case schema.ConditionGradeForParts:
		return "For Parts / Not Working"
	}
	return string(g)
}

// CalculateOverallGrade returns the worst-scoring part grade.
func CalculateOverallGrade(parts schema.ConditionParts) schema.ConditionGrade {
	all := []schema.ConditionGrade{
		parts.Lid,
		parts.Back,
		parts.Sides,
		parts.Keyboard,
		parts.Trackpad,
		parts.Screen,
	}

	worst := schema.ConditionGradeExcellent
	for _, g := range all {
		if schema.ConditionGradeScore(g) < schema.ConditionGradeScore(worst) {
			worst = g
		}
	}
	return worst
}
