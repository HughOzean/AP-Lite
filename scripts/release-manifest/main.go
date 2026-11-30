// Command release-manifest signs the two AP Lite release archives or verifies
// the signed update manifest against the archives being distributed.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type asset struct {
	Name   string `json:"name"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}
type manifest struct {
	Version string           `json:"version"`
	Assets  map[string]asset `json:"assets"`
}

var stableVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func fingerprint(dir, name string) (asset, error) {
	f, err := os.Open(filepath.Join(dir, name))
	if err != nil {
		return asset{}, err
	}
	defer f.Close()
	hash := sha256.New()
	size, err := io.Copy(hash, f)
	if err != nil {
		return asset{}, err
	}
	if size == 0 || size > 256<<20 {
		return asset{}, fmt.Errorf("release archive %s must be between 1 byte and 256 MiB", name)
	}
	return asset{Name: name, SHA256: hex.EncodeToString(hash.Sum(nil)), Size: size}, nil
}

func run() error {
	dir := flag.String("dist", "dist", "directory containing the release archives")
	version := flag.String("version", "", "stable X.Y.Z release version")
	pubFile := flag.String("public-key", "build/update-public-key.txt", "base64 Ed25519 public key file")
	verify := flag.Bool("verify", false, "verify the signature and both release archives")
	flag.Parse()
	if !stableVersion.MatchString(*version) {
		return errors.New("a stable X.Y.Z version is required")
	}
	for _, n := range strings.Split(*version, ".") {
		if _, err := strconv.ParseUint(n, 10, 32); err != nil {
			return errors.New("release version components must fit in an unsigned 32-bit integer")
		}
	}
	encoded, err := os.ReadFile(*pubFile)
	if err != nil {
		return err
	}
	pub, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("invalid public key")
	}
	m := manifest{Version: *version, Assets: map[string]asset{}}
	for platform, name := range map[string]string{"darwin-universal": "AP-Lite-macOS-universal.zip", "windows-amd64": "AP-Lite-Windows-x64.zip"} {
		m.Assets[platform], err = fingerprint(*dir, name)
		if err != nil {
			return err
		}
	}
	body, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	body = append(body, '\n')
	manifestPath := filepath.Join(*dir, "update.json")
	sigPath := manifestPath + ".sig"
	if *verify {
		got, err := os.ReadFile(manifestPath)
		if err != nil {
			return err
		}
		txt, err := os.ReadFile(sigPath)
		if err != nil {
			return err
		}
		sig, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(string(txt)))
		if err != nil || !ed25519.Verify(pub, got, sig) {
			return errors.New("update manifest signature mismatch")
		}
		if !bytes.Equal(got, body) {
			return errors.New("signed version, file sizes or hashes differ from release archives")
		}
		return nil
	}
	seed, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(os.Getenv("APLITE_UPDATE_SIGNING_SEED")))
	if err != nil || len(seed) != ed25519.SeedSize {
		return errors.New("APLITE_UPDATE_SIGNING_SEED must contain a base64-encoded 32-byte Ed25519 seed")
	}
	key := ed25519.NewKeyFromSeed(seed)
	if !bytes.Equal(key.Public().(ed25519.PublicKey), pub) {
		return errors.New("signing seed does not match the public key compiled into this release")
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(key, body)) + "\n"
	if err = os.WriteFile(manifestPath, body, 0644); err != nil {
		return err
	}
	return os.WriteFile(sigPath, []byte(sig), 0644)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
