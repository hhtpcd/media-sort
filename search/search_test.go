package mediasearch

import (
	"errors"
	"testing"
	"testing/synctest"
)

func TestConcurrentSearchSharesFailure(t *testing.T) {
	previous := movieSearches
	t.Cleanup(func() { movieSearches = previous })
	synctest.Test(t, func(t *testing.T) {
		providerErr := errors.New("provider unavailable")
		unblock := make(chan struct{})
		calls := 0
		movieSearches = []search{func(string, string, MediaType) ([]Result, error) {
			calls++
			<-unblock
			return nil, providerErr
		}}
		errs := make(chan error, 2)
		lookup := func() {
			_, err := Search("concurrent search failure", "", "movie")
			errs <- err
		}

		go lookup()
		synctest.Wait()
		go lookup()
		synctest.Wait()
		close(unblock)

		for range 2 {
			if err := <-errs; err == nil || err.Error() != "No results (provider unavailable)" {
				t.Errorf("Search error = %v, want the provider failure", err)
			}
		}
		if calls != 1 {
			t.Errorf("provider calls = %d, want 1", calls)
		}
	})
}
