//go:build !windows

package f95session

func runBrowser(_, _, _, _ string, _ func(string) bool) (response, error) {
	return response{}, ErrBlocked
}
