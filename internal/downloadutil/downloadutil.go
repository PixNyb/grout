package downloadutil

import (
	"crypto/tls"
	"grout/internal"
	"grout/internal/artutil"
	"grout/internal/imageutil"
	"grout/romm"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"go.uber.org/atomic"
)

func ArtworkJobToDownload(
	platform romm.Platform,
	job artutil.ArtworkJob,
	config internal.Config,
) gabagool.Download {
	dir := config.GetAssetDirectory(platform, job.Kind)

	filename := job.FileName
	if job.IsPrimary {
		filename = job.FileNameBase
	}

	download := gabagool.Download{
		URL:         job.URL,
		Location:    filepath.Join(dir, filename),
		DisplayName: filename,
	}

	return download
}

// Should probably move to this at some point, but since the progress bar will suffer
// from the fact that the atomic float can't be passed to the actual download manager
// we use our own http clients...
func ProcessArtworkJobsAsGabagoolDM(
	platform romm.Platform,
	jobs []artutil.ArtworkJob,
	config internal.Config,
	headers map[string]string,
	insecureSkipVerify bool,
) ([]gabagool.Download, []error) {
	logger := gabagool.GetLogger()
	downloads := make([]gabagool.Download, 0, len(jobs))
	errors := make([]error, 0)

	for _, job := range jobs {
		client := &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
			},
		}

		url := job.URL

		// Determine if the job URL is valid and reachable
		resp, err := client.Head(url)
		if err != nil || resp.StatusCode >= 400 {
			logger.Warn("Failed to reach main URL for asset, falling back...", job.URL, job.FallbackURL, resp.StatusCode)
			url = job.FallbackURL
		}

		download := ArtworkJobToDownload(platform, job, config)
		download.URL = url // Meh, should probably be cleaned up at some point

		downloads = append(downloads, download)
	}

	downloadManager, err := gabagool.DownloadManager(
		downloads,
		headers,
		gabagool.DownloadManagerOptions{
			SkipSSLVerification: insecureSkipVerify,
		},
	)

	if err != nil {
		errors = append(errors, err)
	}

	for _, err := range downloadManager.Failed {
		errors = append(errors, err.Error)
	}

	return downloadManager.Completed, errors
}

func ProcessArtworkJobs(
	platform romm.Platform,
	jobs []artutil.ArtworkJob,
	config internal.Config,
	headers map[string]string,
	progressFloat *atomic.Float64,
	insecureSkipVerify bool,
) {
	logger := gabagool.GetLogger()
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: insecureSkipVerify},
		},
	}

	totalJobs := len(jobs)
	successCount := 0
	failureCount := 0

	for _, job := range jobs {
		url := job.URL

		// Determine if the job URL is valid and reachable
		resp, err := client.Head(url)
		if err != nil || resp.StatusCode >= 400 {
			logger.Warn("Failed to reach main URL for asset, falling back...", "URL:", job.URL, "Fallback URL:", job.FallbackURL, "Status Code:", resp.StatusCode)
			url = job.FallbackURL
		}

		directory := filepath.Dir(config.GetAssetDirectory(platform, job.Kind))
		if err := os.MkdirAll(directory, 0755); err != nil {
			logger.Warn("Failed to create directory for asset:", directory, err)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}

		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			logger.Warn("Failed to create request for asset:", "URL:", url, "Error:", err)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}

		for key, value := range headers {
			req.Header.Set(key, value)
		}

		resp, err = client.Do(req)
		if err != nil {
			logger.Warn("Failed to download asset:", "URL:", url, "Error:", err)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			logger.Warn("Failed to download asset (HTTP error):", "URL:", url, "Status Code:", resp.StatusCode)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}

		download := ArtworkJobToDownload(platform, job, config)

		file, err := os.Create(download.Location)
		if err != nil {
			logger.Warn("Failed to create file for asset:", "Location:", download.Location, "Error:", err)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}
		defer file.Close()

		_, err = io.Copy(file, resp.Body)
		if err != nil {
			logger.Warn("Failed to save asset to file:", "Location:", download.Location, "Error:", err)
			os.Remove(download.Location)
			failureCount++
			updateProgress(progressFloat, successCount, failureCount, totalJobs)
			continue
		}

		if job.IsImage {
			if err := imageutil.ProcessArtImage(download.Location); err != nil {
				logger.Warn("Failed to process image asset:", "Location:", download.Location, "Error:", err)
				failureCount++
				updateProgress(progressFloat, successCount, failureCount, totalJobs)
				continue
			}
		}

		job.IsCompleted = true
		successCount++
		updateProgress(progressFloat, successCount, failureCount, totalJobs)
	}
}

func updateProgress(progressFloat *atomic.Float64, successCount, failureCount, totalJobs int) {
	if totalJobs > 0 {
		progress := float64(successCount+failureCount) / float64(totalJobs)
		progressFloat.Store(progress)
	}
}
