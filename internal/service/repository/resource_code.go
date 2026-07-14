package repository

import (
	"strings"

	"github.com/google/uuid"
)

const generatedResourceCodeSuffixLength = 12

func generatedResourceCode(prefix string, id uuid.UUID) string {
	compactID := strings.ReplaceAll(id.String(), "-", "")
	suffix := compactID[len(compactID)-generatedResourceCodeSuffixLength:]
	return strings.ToUpper(prefix + "-" + suffix)
}
