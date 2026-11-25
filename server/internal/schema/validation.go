package schema

import (
	"fmt"
	"regexp"
	"strings"
)

var identifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)

const ReferencePattern = `^[0-9a-f]{24}$`

var referenceID = regexp.MustCompile(ReferencePattern)

const NameRule = "must start with a letter and contain up to 63 letters, digits, or underscores"

func ValidName(name string) bool { return identifier.MatchString(name) }

func (f Field) Validate() error {
	if !ValidName(f.Name) {
		return fmt.Errorf("field name %q %s", f.Name, NameRule)
	}
	switch f.Type {
	case "text", "number", "boolean", "password":
		return nil
	case "reference", "references":
		if !ValidName(f.Target) || !ValidName(f.LabelField) {
			return fmt.Errorf("missing reference target or label for %q", f.Name)
		}
		return nil
	default:
		return fmt.Errorf("unknown type %q for %q", f.Type, f.Name)
	}
}

func (c Collection) Validate() error {
	if !ValidName(c.Name) {
		return fmt.Errorf("collection name %s", NameRule)
	}
	if len(c.Fields) == 0 {
		return fmt.Errorf("define at least one field")
	}
	seen := map[string]bool{}
	for _, f := range c.Fields {
		if err := f.Validate(); err != nil {
			return err
		}
		if seen[f.Name] {
			return fmt.Errorf("field %q is defined twice", f.Name)
		}
		seen[f.Name] = true
	}
	return nil
}

func (f Field) validateValue(value any) error {
	switch f.Type {
	case "text":
		if f.Required && strings.TrimSpace(value.(string)) == "" {
			return fmt.Errorf("field %q cannot be blank", f.Name)
		}
	case "reference":
		if !referenceID.MatchString(value.(string)) {
			return fmt.Errorf("field %q expects a reference", f.Name)
		}
	case "references":
		ids := value.([]string)
		if f.Required && len(ids) == 0 {
			return fmt.Errorf("select at least one %s record for %q", f.Target, f.Name)
		}
		seen := make(map[string]bool, len(ids))
		for _, id := range ids {
			if !referenceID.MatchString(id) || seen[id] {
				return fmt.Errorf("field %q expects distinct record IDs", f.Name)
			}
			seen[id] = true
		}
	}
	return nil
}
