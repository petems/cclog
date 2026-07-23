package cli

import (
	"testing"
	"time"

	"github.com/charmbracelet/x/exp/teatest"
	"github.com/petems/claudger/internal/testutil"
	"github.com/petems/claudger/pkg/filepicker"
)

func TestRunTUI_WithTeatest(t *testing.T) {
	// Test the filepicker model directly using teatest
	model := filepicker.NewModel(".", false)
	tm := teatest.NewTestModel(t, model, teatest.WithInitialTermSize(80, 24))

	// Type 'q' to quit immediately for testing
	tm.Type("q")
	tm.WaitFinished(t, teatest.WithFinalTimeout(time.Second*3))

	// Verify the model exists and test completed
	finalModel := tm.FinalModel(t)
	testutil.Diff(t, false, finalModel == nil)
}
