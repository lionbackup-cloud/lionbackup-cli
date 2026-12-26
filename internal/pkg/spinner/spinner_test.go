package spinner

import (
	"errors"
	"testing"
	"time"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/testparams"
)

func TestSpinnerWritesTwoLinesWithoutATerminal(t *testing.T) {
	errFailed := errors.New("failed")

	tests := []struct {
		description string
		verbosity   print.Level
		err         error
		want        string
	}{
		{description: "success", verbosity: print.InfoLevel, want: "Waiting ...\nWaiting ✓\n"},
		{description: "failure", verbosity: print.InfoLevel, err: errFailed, want: "Waiting ...\nWaiting ✗\n"},
		{description: "errors only", verbosity: print.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			params := testparams.NewTestParams()
			params.Printer.Verbosity = tt.verbosity

			got, err := Run2(params.Printer, "Waiting", func() (int, error) {
				time.Sleep(250 * time.Millisecond)
				return 7, tt.err
			})
			if got != 7 || !errors.Is(err, tt.err) {
				t.Errorf("got %d, %v", got, err)
			}

			if params.Err.String() != tt.want {
				t.Errorf("got %q, want %q", params.Err, tt.want)
			}
		})
	}
}
