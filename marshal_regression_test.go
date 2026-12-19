package fincen_test

import (
	"runtime/debug"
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

func TestGetVersion(t *testing.T) {
	original := fincen.Version
	t.Cleanup(func() { fincen.Version = original })

	// A release build sets Version with ldflags. GetVersion returns that value.
	fincen.Version = "v9.9.9"
	require.Equal(t, "v9.9.9", fincen.GetVersion())

	// A build that does not set Version uses the module version from the
	// build information when the toolchain records one.
	fincen.Version = "dev"
	got := fincen.GetVersion()
	require.NotEmpty(t, got)

	info, ok := debug.ReadBuildInfo()
	require.True(t, ok)
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		require.Equal(t, info.Main.Version, got)
	} else {
		require.Equal(t, "dev", got)
	}
}
