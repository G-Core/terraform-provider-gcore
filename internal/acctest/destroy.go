package acctest

import (
	"time"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Polling settings for RetryDestroy. Variables so unit tests can shorten them.
var (
	destroyCheckTimeout  = 60 * time.Second
	destroyCheckInterval = 2 * time.Second
)

// RetryDestroy runs a CheckDestroy function until it passes or the timeout runs
// out, and then returns its last error. A delete can finish while the API still
// returns the resource for a few seconds, so a single check reports it as
// dangling. Wrap every CheckDestroy with it:
//
//	CheckDestroy: acctest.RetryDestroy(testAccCheckExampleDestroy),
func RetryDestroy(check resource.TestCheckFunc) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		deadline := time.Now().Add(destroyCheckTimeout)
		for {
			err := check(s)
			if err == nil || time.Now().After(deadline) {
				return err
			}
			time.Sleep(destroyCheckInterval)
		}
	}
}
