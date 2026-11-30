package auth

import (
	"testing"

	keyring "github.com/zalando/go-keyring"
)

// fakeStore is the in-memory keyring every auth test runs against. No test
// may reach the real keychain (docs/ARRANQUE.md §9), so the real adapter only
// participates in build/binary verification, never in go test.
type fakeStore struct {
	values map[string]string

	getErr    error
	setErr    error
	deleteErr error
}

func (f *fakeStore) Get(service, user string) (string, error) {
	if f.getErr != nil {
		return "", f.getErr
	}
	if f.values == nil {
		return "", keyring.ErrNotFound
	}
	v, ok := f.values[service+"\x00"+user]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return v, nil
}

func (f *fakeStore) Set(service, user, secret string) error {
	if f.setErr != nil {
		return f.setErr
	}
	if f.values == nil {
		f.values = map[string]string{}
	}
	f.values[service+"\x00"+user] = secret
	return nil
}

func (f *fakeStore) Delete(service, user string) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if f.values == nil {
		return keyring.ErrNotFound
	}
	delete(f.values, service+"\x00"+user)
	return nil
}

// setActiveStore swaps the process keyring under test. resetStoreForTest
// restores whatever was installed before the test started.
func setActiveStore(s tokenStore) { activeStore = s }

func resetStoreForTest(t *testing.T) {
	t.Helper()
	prev := activeStore
	t.Cleanup(func() { activeStore = prev })
}

// keyringErrDataTooBig pins the library error the backend translates.
var keyringErrDataTooBig = keyring.ErrSetDataTooBig
