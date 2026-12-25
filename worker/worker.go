package worker

import (
	"context"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/antonybholmes/go-jobs"
	"github.com/antonybholmes/go-sys/log"
)

const (
	TestPythonScript = "./scripts/jobs/test.py"
)

func ProcessFile(ctx context.Context,
	job *jobs.Job,
	inputFiles []*jobs.JobFile,
	workDir string,
	inputPaths []string) ([]string, error) {
	// process the downloaded local file

	// simulate time wait 10 seconds
	time.Sleep(time.Second * 10)

	// if true {
	// 	log.Debug().Msgf("error test")
	// 	return nil, fmt.Errorf("error test")
	// }

	localPath := inputPaths[0]

	log.Info().Str("jobId", job.ID.String()).Str("localPath", inputPaths[0]).Msg("Processing local file")

	outputPath := filepath.Join(workDir, "crispr.txt")

	// Run the shell command
	cmd := exec.Command("python", TestPythonScript, "--file="+localPath, "--out="+outputPath)

	if err := cmd.Run(); err != nil {
		log.Error().Str("jobId", job.ID.String()).Err(err).Msg("Failed to run shell command")
		return nil, err
	}

	outputFiles := []string{outputPath}

	return outputFiles, nil
}
