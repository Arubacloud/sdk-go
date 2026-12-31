package aruba

import (
	"context"
	"slices"
)

// The Compute API accepts one change to the properties of a Cloud Server per update: one network
// interface added, removed or replaced, or the flavor, or the billing period. A request with more
// changes is rejected with 400 MULTIPLE_CHANGES. The metadata (name, tags) is not a property and
// can change together with any of them.

// CloudServerV2Steps returns the sequence of updates that brings current to desired with one
// property change each, in this order: network interfaces (one at a time), flavor, billing
// period. Every step carries the metadata of desired, so a change of name or tags rides along
// with the first request; when only the metadata changes the result is a single step. Nothing
// to change gives no steps.
//
// Interfaces are removed before they are added, but the last one is never removed before its
// replacement is in, so that the server keeps at least one interface; a new interface is
// inserted at the position it has in desired. If the interfaces left are the same as in desired
// but in another order, a last step sends the order of desired.
//
// Each step is a copy of desired: its ID and URI are the ones of the server to update. Fields
// not set on desired (flavor, billing period) keep the value of current.
func CloudServerV2Steps(current, desired *CloudServerV2) []*CloudServerV2 {
	nics := slices.Clone(current.nicURIs)
	flavor, billing := current.flavor, current.billingPeriod
	var steps []*CloudServerV2
	emit := func() { steps = append(steps, desired.withProperties(flavor, billing, nics)) }

	want := desired.nicURIs
	for !slices.Equal(nics, want) {
		var removed, added []string
		for _, n := range nics {
			if !slices.Contains(want, n) {
				removed = append(removed, n)
			}
		}
		for _, n := range want {
			if !slices.Contains(nics, n) {
				added = append(added, n)
			}
		}
		switch {
		case len(removed) > 0 && (len(nics) > 1 || len(added) == 0):
			nics = slices.DeleteFunc(slices.Clone(nics), func(n string) bool { return n == removed[0] })
		case len(added) > 0:
			nics = insertInOrder(nics, added[0], want)
		default: // same interfaces, another order
			nics = slices.Clone(want)
		}
		emit()
	}
	if f := desired.flavor; f != nil && (flavor == nil || *f != *flavor) {
		flavor = f
		emit()
	}
	if b := desired.billingPeriod; b != nil && (billing == nil || *b != *billing) {
		billing = b
		emit()
	}
	if len(steps) == 0 && metadataChanged(current, desired) {
		emit()
	}
	return steps
}

// UpdateCloudServerV2InSteps applies the changes from current to desired as the sequence of
// CloudServerV2Steps: after each update it waits until the server is ready again (opts are the
// options of WaitUntilReady), reads it and calls onStep, if not nil, with the server as it is
// now. On error it returns the last server read (current if no step completed) with the error,
// so that the caller knows which changes are already applied. With no changes it returns current
// without calling the API.
func UpdateCloudServerV2InSteps(ctx context.Context, client CloudServersV2Client, current, desired *CloudServerV2,
	onStep func(done, total int, server *CloudServerV2), opts ...WaitOption) (*CloudServerV2, error) {
	server := current
	steps := CloudServerV2Steps(current, desired)
	for i := range steps {
		// every step after the first starts from the server as read, not from the plan
		step := steps[i]
		if i > 0 {
			step = server.withProperties(step.flavor, step.billingPeriod, step.nicURIs)
			step.metadataMixin = metadataMixin{name: desired.name, tags: slices.Clone(desired.tags)}
			step.userData = desired.userData
		}
		updated, err := client.Update(ctx, step)
		if err != nil {
			return server, err
		}
		if err := updated.WaitUntilReady(ctx, opts...); err != nil {
			return server, err
		}
		fresh, err := client.Get(ctx, URI(updated.URI()))
		if err != nil {
			return server, err
		}
		server = fresh
		if onStep != nil {
			onStep(i+1, len(steps), server)
		}
	}
	return server, nil
}

// withProperties returns a copy of c with the given flavor, billing period and interfaces.
func (c *CloudServerV2) withProperties(flavor *CloudServerFlavor, billing *BillingPeriod, nics []string) *CloudServerV2 {
	s := *c
	s.flavor, s.billingPeriod, s.nicURIs = flavor, billing, slices.Clone(nics)
	return &s
}

// insertInOrder inserts n into nics before the first interface that follows it in want.
func insertInOrder(nics []string, n string, want []string) []string {
	after := want[slices.Index(want, n)+1:]
	pos := slices.IndexFunc(nics, func(x string) bool { return slices.Contains(after, x) })
	if pos < 0 {
		pos = len(nics)
	}
	return slices.Insert(slices.Clone(nics), pos, n)
}

func metadataChanged(current, desired *CloudServerV2) bool {
	return current.Name() != desired.Name() || !slices.Equal(current.Tags(), desired.Tags())
}
