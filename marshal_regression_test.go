package fincen_test

import (
	"testing"

	"github.com/moov-io/fincen"
	"github.com/moov-io/fincen/pkg/batch"
	"github.com/stretchr/testify/require"
)

func TestMarshal_EmptyBatchNoPanic(t *testing.T) {
	report, err := batch.CreateReportWithBuffer([]byte("<EFilingBatchXML></EFilingBatchXML>"))
	require.NoError(t, err)
	require.NotPanics(t, func() {
		_, _ = fincen.Marshal(report)
	})
}

// callLog records the Validate calls. It is shared by pointer, because the Validate
// methods have value receivers.
type callLog struct {
	calls [][]string
}

// partyChild records the arguments that its Validate method receives.
type partyChild struct {
	log *callLog
	id  string
}

func (c partyChild) Validate(args ...string) error {
	c.log.calls = append(c.log.calls, append([]string{c.id}, args...))
	return nil
}

// plainChild has a Validate method with no arguments, like the primitive types.
type plainChild struct {
	log *callLog
}

func (c plainChild) Validate() error {
	c.log.calls = append(c.log.calls, []string{"plain"})
	return nil
}

type partyParent struct {
	Value   partyChild
	Pointer *partyChild
	List    []*partyChild
	Plain   plainChild
}

// TestValidate_PassesArgumentsToChildren checks that Validate sends its arguments to
// each child Validate(args ...string) method, and calls a Validate() method with no
// arguments.
func TestValidate_PassesArgumentsToChildren(t *testing.T) {
	log := &callLog{}
	p := partyParent{
		Value:   partyChild{log: log, id: "value"},
		Pointer: &partyChild{log: log, id: "pointer"},
		List:    []*partyChild{{log: log, id: "list"}},
		Plain:   plainChild{log: log},
	}

	require.NoError(t, fincen.Validate(&p, "15", "true"))
	require.ElementsMatch(t, [][]string{
		{"value", "15", "true"},
		{"pointer", "15", "true"},
		{"list", "15", "true"},
		{"plain"},
	}, log.calls)

	log.calls = nil
	require.NoError(t, fincen.Validate(&p))
	require.ElementsMatch(t, [][]string{
		{"value"},
		{"pointer"},
		{"list"},
		{"plain"},
	}, log.calls)
}
