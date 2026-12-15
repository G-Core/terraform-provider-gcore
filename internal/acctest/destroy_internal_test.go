package acctest

import (
	"errors"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestRetryDestroy(t *testing.T) {
	destroyCheckTimeout, destroyCheckInterval = 50*time.Millisecond, time.Millisecond
	t.Cleanup(func() { destroyCheckTimeout, destroyCheckInterval = 60*time.Second, 2*time.Second })

	stillExists := errors.New("subnet s1 still exists")

	// The API can still return a resource for a few seconds after its delete
	// finished, so a check that passes on a later try is not a dangling resource.
	t.Run("a check that passes later passes", func(t *testing.T) {
		calls := 0
		err := RetryDestroy(func(*terraform.State) error {
			calls++
			if calls < 3 {
				return stillExists
			}
			return nil
		})(&terraform.State{})
		if err != nil || calls != 3 {
			t.Errorf("err=%v calls=%d, want nil after 3 calls", err, calls)
		}
	})

	t.Run("a check that keeps failing returns its last error", func(t *testing.T) {
		err := RetryDestroy(func(*terraform.State) error { return stillExists })(&terraform.State{})
		if !errors.Is(err, stillExists) {
			t.Errorf("err=%v, want %v", err, stillExists)
		}
	})
}
