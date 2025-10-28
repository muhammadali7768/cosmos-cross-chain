package types

import fmt "fmt"

// NewParams creates a new Params instance.
func NewParams() Params {
	return Params{
		Admins:       []string{},
		DefaultAdmin: "",
	}
}

// DefaultParams returns a default set of parameters.
func DefaultParams() Params {
	return NewParams()
}

// Validate validates the set of params.
func (p Params) Validate() error {
	// It's okay if no admins exist at genesis — they'll be added later.
	if len(p.Admins) == 0 && p.DefaultAdmin == "" {
		return nil
	}

	if len(p.Admins) == 0 {
		return fmt.Errorf("if default admin is set, admins list cannot be empty")
	}

	if p.DefaultAdmin == "" {
		return fmt.Errorf("default admin cannot be empty when admins list exists")
	}

	return nil
}
