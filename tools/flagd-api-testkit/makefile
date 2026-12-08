.PHONY: update-features

# Copies the evaluator features and flags from the flagd provider's flagd-testbed submodule.
# Afterwards, set TestbedVersion in testkit.go to the submodule's version.txt.
TESTBED := ../../providers/flagd/flagd-testbed

update-features:
	rm -f features/*.feature
	cp $(TESTBED)/evaluator/gherkin/*.feature features/
	cp $(TESTBED)/evaluator/flags/testkit-flags.json flags/
	@echo "testbed version: v$$(cat $(TESTBED)/version.txt)"
