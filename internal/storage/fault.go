package storage

import "fmt"

type FaultPoint string

const (
	FaultInitConfigPublished  FaultPoint = "init.config-published"
	FaultInitDatabaseCreated  FaultPoint = "init.database-created"
	FaultMigrationBeforeApply FaultPoint = "migration.before-apply"
	FaultConfigBeforeRename   FaultPoint = "config.before-rename"
)

var faultHook func(FaultPoint) error

// SetFaultHook is intended for deterministic fault-injection tests.
// A nil hook restores normal operation. Production callers must not depend on it.
func SetFaultHook(hook func(FaultPoint) error) {
	faultHook = hook
}

func injectFault(point FaultPoint) error {
	if faultHook == nil {
		return nil
	}
	if err := faultHook(point); err != nil {
		return fmt.Errorf("injected fault at %s: %w", point, err)
	}
	return nil
}

// TriggerFault invokes the test fault hook at a publication boundary.
func TriggerFault(point FaultPoint) error {
	return injectFault(point)
}
