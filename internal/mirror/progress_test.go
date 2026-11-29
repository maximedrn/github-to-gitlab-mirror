package mirror

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPushProgressRedactsAcrossPackets(test *testing.T) {
	var outputPath string = filepath.Join(test.TempDir(), "progress.log")
	output, createError := os.Create(outputPath)
	if createError != nil {
		test.Fatal(createError)
	}
	test.Cleanup(func() { _ = output.Close() })
	var progress = redactingProgress{
		writer:         output,
		secrets:        []string{"test-token"},
		repositoryPath: "/private-team/private-project",
	}
	for _, packet := range []string{
		"remote: pre-receive hook declined for private-team/private-",
		"project: test-",
		"token\nremote: final message for private-project",
	} {
		var written, writeError = progress.Write([]byte(packet))
		if writeError != nil || written != len(packet) {
			test.Fatalf("Writing packet consumed %d bytes: %v", written, writeError)
		}
	}
	if flushError := progress.flush(); flushError != nil {
		test.Fatal(flushError)
	}
	contents, readError := os.ReadFile(outputPath)
	if readError != nil {
		test.Fatal(readError)
	}
	for _, hidden := range []string{"test-token", "private-team", "private-project"} {
		if strings.Contains(string(contents), hidden) {
			test.Error("Progress disclosed a sensitive value")
		}
	}
	if !strings.Contains(string(contents), "pre-receive hook declined") {
		test.Error("The remote rejection reason was lost")
	}
	if !strings.Contains(string(contents), "remote: final message for p***t") {
		test.Error("The final progress line was lost")
	}
}
