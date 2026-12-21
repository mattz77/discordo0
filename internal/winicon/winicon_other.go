//go:build !windows

package winicon

// Apply is a no-op outside Windows.
func Apply() (restore func()) { return func() {} }
