// Package update manages signed, stable releases of AP Lite.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Release builds set these values using the Go linker.
var Version = "0.0.0-dev"
var PublicKey string

const releases = "https://github.com/HughOzean/AP-Lite/releases"
const maxArchive = 256 << 20

type asset struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type manifest struct {
	Version string           `json:"version"`
	Assets  map[string]asset `json:"assets"`
}

func platform() (key, filename string) {
	switch runtime.GOOS {
	case "darwin":
		return "darwin-universal", "AP-Lite-macOS-universal.zip"
	case "windows":
		if runtime.GOARCH == "amd64" {
			return "windows-amd64", "AP-Lite-Windows-x64.zip"
		}
	}
	return "", ""
}
func numbers(version string) ([3]uint64, error) {
	var nums [3]uint64
	parts := strings.Split(version, ".")
	if len(parts) == 3 {
		for i, s := range parts {
			n, err := strconv.ParseUint(s, 10, 32)
			if err != nil || strconv.FormatUint(n, 10) != s {
				return nums, errors.New("invalid stable release version")
			}
			nums[i] = n
		}
		return nums, nil
	}
	return nums, errors.New("invalid stable release version")
}
func newer(v, current string) (bool, error) {
	a, err := numbers(v)
	if err != nil {
		return false, err
	}
	b, err := numbers(current)
	if err != nil {
		return false, err
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i], nil
		}
	}
	return false, nil
}
func verify(raw, sig []byte, key, platformKey, filename string) (manifest, asset, error) {
	var m manifest
	var a asset
	pub, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return m, a, errors.New("missing release verification key")
	}
	signature, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || !ed25519.Verify(pub, raw, signature) {
		return m, a, errors.New("release signature verification failed")
	}
	if err = json.Unmarshal(raw, &m); err != nil {
		return m, a, err
	}
	if _, err = numbers(m.Version); err != nil {
		return m, a, err
	}
	a = m.Assets[platformKey]
	digest, err := hex.DecodeString(a.SHA256)
	if err != nil || len(digest) != sha256.Size || a.SHA256 != strings.ToLower(a.SHA256) || a.Name != filename || a.Size <= 0 || a.Size > maxArchive {
		return m, a, fmt.Errorf("invalid release asset for %s", platformKey)
	}
	return m, a, nil
}
func limitedFile(path string, maxSize int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return limitedRead(f, maxSize)
}
