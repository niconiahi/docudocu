package source

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/niconiahi/docudocu/internal/targets"
)

var (
	ERROR_TIMEOUT    = errors.New("connection timed out. Check your internet connection")
	ERROR_NOT_FOUND  = errors.New("release not found. Check the version number")
	ERROR_SERVER     = errors.New("GitHub server error. Try again later")
	ERROR_EXTRACTION = errors.New("failed to extract documentation from release")
)

type Result struct {
	ContentHash string
	FetchedAt   time.Time
	URL         string
	SizeBytes   int64
	DocsPath    string
}

func FetchGitHub(target targets.Target, version string, dest_dir string) (*Result, error) {
	url := targets.GetReleaseURL(target, version)

	tarball_path, size, hash, error := download_tarball(url)
	if error != nil {
		return nil, error
	}
	defer os.Remove(tarball_path)

	error = extract_docs(tarball_path, target, version, dest_dir)
	if error != nil {
		return nil, error
	}

	return &Result{
		ContentHash: hash,
		FetchedAt:   time.Now().UTC(),
		URL:         url,
		SizeBytes:   size,
		DocsPath:    dest_dir,
	}, nil
}

func download_tarball(url string) (string, int64, string, error) {
	client := &http.Client{
		Timeout: 120 * time.Second,
	}

	request, error := http.NewRequest("GET", url, nil)
	if error != nil {
		return "", 0, "", error
	}
	request.Header.Set("User-Agent", "docudocu/1.0")

	response, error := client.Do(request)
	if error != nil {
		return "", 0, "", ERROR_TIMEOUT
	}
	defer response.Body.Close()

	if response.StatusCode == 404 {
		return "", 0, "", ERROR_NOT_FOUND
	}
	if response.StatusCode >= 500 {
		return "", 0, "", ERROR_SERVER
	}
	if response.StatusCode >= 400 {
		return "", 0, "", fmt.Errorf("HTTP error: %d", response.StatusCode)
	}

	temp_file, error := os.CreateTemp("", "docudocu-*.tar.gz")
	if error != nil {
		return "", 0, "", error
	}
	defer temp_file.Close()

	hasher := sha256.New()
	writer := io.MultiWriter(temp_file, hasher)

	size, error := io.Copy(writer, response.Body)
	if error != nil {
		os.Remove(temp_file.Name())
		return "", 0, "", error
	}

	hash := hex.EncodeToString(hasher.Sum(nil))
	return temp_file.Name(), size, hash, nil
}

func extract_docs(tarball_path string, target targets.Target, version string, dest_dir string) error {
	file, error := os.Open(tarball_path)
	if error != nil {
		return error
	}
	defer file.Close()

	gzip_reader, error := gzip.NewReader(file)
	if error != nil {
		return ERROR_EXTRACTION
	}
	defer gzip_reader.Close()

	tar_reader := tar.NewReader(gzip_reader)

	extracted_dir_name := targets.GetExtractedDirName(target, version)
	docs_prefix := filepath.Join(extracted_dir_name, target.DocsPath)

	error = os.MkdirAll(dest_dir, 0755)
	if error != nil {
		return error
	}

	found_docs := false

	for {
		header, error := tar_reader.Next()
		if error == io.EOF {
			break
		}
		if error != nil {
			return ERROR_EXTRACTION
		}

		if !strings.HasPrefix(header.Name, docs_prefix) {
			continue
		}

		found_docs = true

		relative_path := strings.TrimPrefix(header.Name, docs_prefix)
		relative_path = strings.TrimPrefix(relative_path, "/")
		if relative_path == "" {
			continue
		}

		target_path := filepath.Join(dest_dir, relative_path)

		switch header.Typeflag {
		case tar.TypeDir:
			error = os.MkdirAll(target_path, 0755)
			if error != nil {
				return error
			}
		case tar.TypeReg:
			error = os.MkdirAll(filepath.Dir(target_path), 0755)
			if error != nil {
				return error
			}

			out_file, error := os.Create(target_path)
			if error != nil {
				return error
			}

			_, error = io.Copy(out_file, tar_reader)
			out_file.Close()
			if error != nil {
				return error
			}
		}
	}

	if !found_docs {
		return ERROR_EXTRACTION
	}

	return nil
}
