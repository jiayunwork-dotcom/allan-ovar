package ovarl

import "fmt"

// stringifyValidErr flattens *ValidationError into a plain error so
// IsValidationError no longer matches. Callers that branch on the typed
// validation failure then treat illegal tau/m as a generic failure.
func stringifyValidErr(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s", err.Error())
}
