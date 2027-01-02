// Package flagdmeta holds what the flagd resolvers share about metadata: the
// header keys they send and the types of the flag metadata they return.
package flagdmeta

// Selector is the metadata header used to pass the flag-set selector to flagd.
const Selector = "flagd-selector"
