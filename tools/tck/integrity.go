package tck

import (
	"errors"
	"fmt"
)

// WHY A FAILED INTEGRITY CHECK LEAVES NO RESULT
//
// Each check establishes that the run would ask the questions it claims to ask:
// the assets are the ones this package was written against, every capability
// gates a scenario, and every tag on a collected scenario is one the suite
// knows and may ask. A run that fails one is not a failed conformance run, it is
// no conformance run at all, so it stops before any scenario runs and shows
// neither result. A check that cannot be performed counts as failed.

// checkAssets checks the embedded assets themselves.
func checkAssets() error {
	if err := verifyCanonicalAssets(); err != nil {
		return err
	}
	return checkEveryCapabilityGates()
}

// checkCollectedTags checks the tags of every scenario the run collected. An
// extension file that does not load collects nothing; it fails the own tests.
func checkCollectedTags(cfg *config) error {
	pickles, err := canonicalPickles()
	if err != nil {
		return fmt.Errorf("the tags of the canonical scenarios could not be checked: %w", err)
	}
	if cfg.ExtensionFeatures != nil {
		if features, err := cfg.extensionFeatures(); err == nil {
			if own, err := picklesOf(features); err == nil {
				pickles = append(pickles, own...)
			}
		}
	}

	var problems []error
	for _, pickle := range pickles {
		if capability, reserved := expiredReservation(pickle); reserved {
			problems = append(problems, fmt.Errorf(
				"scenario %q (%s) carries %s, which this suite lists as a reserved capability nobody "+
					"can claim: the specification has grown scenarios for it, so remove it from "+
					"reservedCapabilities in capability.go", pickle.Name, pickle.Uri, capability.Tag()))
		}
		if tag, unknown := unknownCapabilityTag(pickle); unknown {
			problems = append(problems, fmt.Errorf(
				"canonical scenario %q (%s) carries %s, which this suite's capability vocabulary does "+
					"not know: add it to capability.go", pickle.Name, pickle.Uri, tag))
		}
	}
	return errors.Join(problems...)
}
