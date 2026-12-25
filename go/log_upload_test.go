package tailscale

import (
	"os"
	"testing"

	"tailscale.com/envknob"
)

func TestDisableLogUploadsTurnsOnNoLogsMode(t *testing.T) {
	const env = "TS_NO_LOGS_NO_SUPPORT"
	previous, hadPrevious := os.LookupEnv(env)
	t.Cleanup(func() {
		envknob.Setenv(env, previous)
		if !hadPrevious {
			_ = os.Unsetenv(env)
		}
	})

	envknob.Setenv(env, "")
	if envknob.NoLogsNoSupport() {
		t.Fatal("test setup did not clear the no-logs setting")
	}
	disableLogUploads()
	if !envknob.NoLogsNoSupport() {
		t.Fatal("log uploads are still enabled")
	}
}
