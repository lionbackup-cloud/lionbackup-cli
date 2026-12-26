//go:build !windows

package create

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/utils"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/sdk"
)

// lockedBuffer: the note about the interrupt comes from another goroutine.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.buf.String()
}

type fakeAPI struct {
	t                *testing.T
	interruptCreate  bool
	interruptPause   bool
	interruptWaiting bool
	createErr        error
	waitErr          error
	waits            int
}

func (f *fakeAPI) interrupt() {
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGINT); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fakeAPI) CreateToken(ctx context.Context, _ string, _ map[string]any) (*sdk.CreatedToken, error) {
	if f.interruptCreate {
		f.interrupt()
		time.Sleep(100 * time.Millisecond)
	}

	if f.interruptPause {
		f.interrupt()

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(5 * time.Second):
			f.t.Error("the interrupt did not end the pause before a retry")
		}
	}

	if f.createErr != nil {
		return nil, f.createErr
	}

	return &sdk.CreatedToken{ID: "id", Type: "write", Secret: "s3cr3t", ZoneReady: utils.Ptr(false)}, nil
}

func (f *fakeAPI) WaitZoneReady(ctx context.Context, _, _ string, _ time.Duration) (time.Duration, error) {
	f.waits++

	if f.interruptWaiting {
		f.interrupt()
	}

	if f.interruptWaiting || f.interruptCreate {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(5 * time.Second):
			f.t.Error("the interrupt did not end the wait")
		}
	}

	return 0, f.waitErr
}

func TestCreateTokenNeverLosesTheSecret(t *testing.T) {
	tests := []struct {
		description string
		api         fakeAPI
		async       bool
		wantReady   bool
		wantWaits   int
		wantErr     bool
		wantOutput  string
	}{
		{description: "zone confirms", wantReady: true, wantWaits: 1},
		{description: "async does not wait", async: true},
		{description: "interrupted while waiting", api: fakeAPI{interruptWaiting: true}, wantWaits: 1, wantOutput: "Stopped waiting"},
		{description: "interrupted while creating", api: fakeAPI{interruptCreate: true}, wantWaits: 1, wantOutput: "press Ctrl-C again"},
		{description: "interrupted before a retry", api: fakeAPI{interruptPause: true}, wantErr: true, wantOutput: "Interrupted"},
		{description: "timeout", api: fakeAPI{waitErr: sdk.ErrZoneSyncTimeout}, wantWaits: 1, wantOutput: "not confirmed the token within"},
		{description: "check fails", api: fakeAPI{waitErr: errors.New("offline")}, wantWaits: 1, wantOutput: "offline"},
		{description: "not created", api: fakeAPI{createErr: errors.New("refused")}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			errOut := &lockedBuffer{}
			p := print.NewPrinter(&bytes.Buffer{}, &bytes.Buffer{}, errOut)
			model := fixtureInputModel(func(model *inputModel) { model.Async = tt.async })

			tt.api.t = t

			resp, err := createToken(context.Background(), p, &tt.api, model)
			if (err != nil) != tt.wantErr {
				t.Fatalf("createToken() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				if tt.api.interruptPause && !strings.Contains(err.Error(), "no token was created") {
					t.Errorf("got %v", err)
				}

				return
			}

			if resp.Secret != "s3cr3t" || *resp.ZoneReady != tt.wantReady || tt.api.waits != tt.wantWaits {
				t.Errorf("secret %q, zone ready %v, %d waits; want the secret, %v, %d", resp.Secret, *resp.ZoneReady, tt.api.waits, tt.wantReady, tt.wantWaits)
			}

			if got := errOut.String(); !strings.Contains(got, tt.wantOutput) {
				t.Errorf("output %q lacks %q", got, tt.wantOutput)
			}
		})
	}
}
