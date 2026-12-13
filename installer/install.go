package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	modID            = "nexora_foundation"
	minecraftVersion = "26.1.2"
	managedName      = "nexora-foundation.jar"
	receiptName      = ".nexora-installed"
	maxMetadataBytes = 64 * 1024
	maxJarBytes      = 64 * 1024 * 1024
)

type releaseMetadata struct {
	ID          string            `json:"id"`
	Version     string            `json:"version"`
	Environment string            `json:"environment"`
	Depends     map[string]string `json:"depends"`
	Loader      string            `json:"-"`
}

func readManifest(files []*zip.File) ([]byte, error) {
	var manifest *zip.File
	for _, file := range files {
		if file.Name == "fabric.mod.json" {
			if manifest != nil {
				return nil, errors.New("multiple Fabric metadata entries")
			}
			manifest = file
		}
	}
	if manifest == nil || manifest.UncompressedSize64 > maxMetadataBytes {
		return nil, errors.New("missing or oversized Fabric metadata")
	}
	reader, err := manifest.Open()
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, maxMetadataBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxMetadataBytes {
		return nil, errors.New("oversized Fabric metadata")
	}
	return data, nil
}

func validateRelease(data []byte) (releaseMetadata, error) {
	var metadata releaseMetadata
	if len(data) > maxJarBytes {
		return metadata, errors.New("bundled JAR exceeds the size limit")
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return metadata, err
	}
	manifest, err := readManifest(archive.File)
	if err != nil {
		return metadata, err
	}
	if err := json.Unmarshal(manifest, &metadata); err != nil {
		return metadata, err
	}
	loader, hasMinimum := strings.CutPrefix(metadata.Depends["fabricloader"], ">=")
	if metadata.ID != modID || metadata.Environment != "client" ||
		metadata.Depends["minecraft"] != "="+minecraftVersion || !hasMinimum {
		return metadata, errors.New("bundled JAR does not match the Nexora Fabric client target")
	}
	if _, err := parseVersion(loader); err != nil {
		return metadata, fmt.Errorf("invalid Fabric Loader minimum: %w", err)
	}
	if _, err := parseVersion(metadata.Version); err != nil {
		return metadata, err
	}
	metadata.Loader = loader
	return metadata, nil
}

func parseVersion(value string) ([3]uint64, error) {
	var version [3]uint64
	parts := strings.Split(value, ".")
	if len(parts) != len(version) {
		return version, fmt.Errorf("expected a release version such as 0.0.1, got %q", value)
	}
	for i, part := range parts {
		number, err := strconv.ParseUint(part, 10, 64)
		if err != nil || strconv.FormatUint(number, 10) != part {
			return version, fmt.Errorf("invalid release version %q", value)
		}
		version[i] = number
	}
	return version, nil
}

func compareVersions(next, current string) (int, error) {
	a, err := parseVersion(next)
	if err != nil {
		return 0, err
	}
	b, err := parseVersion(current)
	if err != nil {
		return 0, err
	}
	for i, value := range a {
		switch {
		case value < b[i]:
			return -1, nil
		case value > b[i]:
			return 1, nil
		}
	}
	return 0, nil
}

func install(gameDir string, data []byte, release releaseMetadata) (string, error) {
	if gameDir == "" {
		return "", errors.New("choose your Fabric profile's existing Game Directory")
	}
	game, err := os.OpenRoot(gameDir)
	if err != nil {
		return "", fmt.Errorf("game directory %q is unavailable: %w", gameDir, err)
	}
	defer game.Close()
	if err := game.Mkdir("mods", 0755); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err := game.Lstat("mods")
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("mods must be a real directory inside the game directory")
	}
	mods, err := game.OpenRoot("mods")
	if err != nil {
		return "", err
	}
	defer mods.Close()
	opened, err := mods.Stat(".")
	if err != nil || !os.SameFile(info, opened) {
		return "", errors.New("mods directory changed during installation; retry")
	}

	const lock = ".nexora-install.lock"
	if err := mods.Mkdir(lock, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", fmt.Errorf("another Nexora installer is active or was interrupted; see the recovery instructions for %q", filepath.Join(mods.Name(), lock))
		}
		return "", err
	}
	defer mods.Remove(lock)

	if err := checkOtherCopies(mods); err != nil {
		return "", err
	}
	current, oldHash, err := installedRelease(mods)
	if err != nil {
		return "", err
	}
	receipt, err := readReceipt(mods)
	if err != nil {
		return "", err
	}
	newHash := digest(data)
	if oldHash == newHash {
		if !ownsHash(receipt, newHash) {
			if err := replaceFile(mods, receiptName, []byte(newHash+"\n")); err != nil {
				return "", err
			}
		}
		return fmt.Sprintf("Nexora %s is already installed in %s.", current, mods.Name()), nil
	}
	if current != "" {
		order, err := compareVersions(release.Version, current)
		if err != nil {
			return "", err
		}
		switch {
		case order < 0:
			return "", fmt.Errorf("Nexora %s is already installed; this installer contains the older %s", current, release.Version)
		case order == 0:
			return "", fmt.Errorf("a different JAR already uses version %s; use a newer versioned installer", current)
		case !ownsHash(receipt, oldHash):
			return "", fmt.Errorf("Nexora %s was not installed by this installer; move %q out of mods and rerun", current, filepath.Join(mods.Name(), managedName))
		}
	}

	// Record both hashes before replacing the JAR. An interrupted update can
	// be retried regardless of which JAR is present when the installer restarts.
	nextReceipt := newHash + "\n"
	if oldHash != "" {
		nextReceipt += oldHash + "\n"
	}
	if err := replaceFile(mods, receiptName, []byte(nextReceipt)); err != nil {
		return "", err
	}
	if _, latestHash, err := installedRelease(mods); err != nil || latestHash != oldHash {
		return "", errors.New("Nexora JAR changed during installation; retry")
	}
	if err := replaceFile(mods, managedName, data); err != nil {
		return "", fmt.Errorf("could not write Nexora. Close Minecraft and retry: %w", err)
	}
	if current == "" {
		return fmt.Sprintf("Installed Nexora %s in %s. Launch your Fabric profile.", release.Version, mods.Name()), nil
	}
	return fmt.Sprintf("Updated Nexora %s to %s in %s. Launch your Fabric profile.", current, release.Version, mods.Name()), nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func ownsHash(receipt []string, hash string) bool {
	for _, entry := range receipt {
		if entry == hash {
			return true
		}
	}
	return false
}

func readReceipt(mods *os.Root) ([]string, error) {
	data, err := readRegularFile(mods, receiptName, 130)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	hashes := strings.Fields(string(data))
	if len(hashes) < 1 || len(hashes) > 2 {
		return nil, errors.New("invalid Nexora installation receipt")
	}
	for _, hash := range hashes {
		decoded, err := hex.DecodeString(hash)
		if err != nil || len(decoded) != sha256.Size {
			return nil, errors.New("invalid Nexora installation receipt")
		}
	}
	return hashes, nil
}

func readRegularFile(root *os.Root, name string, limit int64) ([]byte, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > limit {
		return nil, fmt.Errorf("%q is not a supported regular file", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("%q changed while opening", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("%q exceeds the size limit", name)
	}
	return data, err
}

func installedRelease(mods *os.Root) (version, hash string, err error) {
	data, err := readRegularFile(mods, managedName, maxJarBytes)
	if errors.Is(err, os.ErrNotExist) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	current, err := validateRelease(data)
	if err != nil {
		return "", "", fmt.Errorf("cannot replace %q: %w", filepath.Join(mods.Name(), managedName), err)
	}
	return current.Version, digest(data), nil
}

func checkOtherCopies(mods *os.Root) error {
	dir, err := mods.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	managed, _ := mods.Lstat(managedName)
	for _, entry := range entries {
		name := entry.Name()
		if name == managedName || strings.HasPrefix(name, ".") ||
			!strings.HasSuffix(name, ".jar") || entry.IsDir() {
			continue
		}
		info, err := mods.Stat(name)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxJarBytes {
			continue
		}
		if strings.EqualFold(name, managedName) && managed != nil && os.SameFile(info, managed) {
			continue
		}
		match, err := isNexoraJar(mods, name, info)
		if err != nil {
			return err
		}
		if match {
			return fmt.Errorf("another Nexora JAR exists at %q; move it out of mods and rerun", filepath.Join(mods.Name(), name))
		}
	}
	return nil
}

func isNexoraJar(mods *os.Root, name string, info os.FileInfo) (bool, error) {
	file, err := mods.Open(name)
	if err != nil {
		return false, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return false, fmt.Errorf("%q changed while opening", name)
	}
	archive, err := zip.NewReader(file, info.Size())
	if err != nil {
		return false, nil
	}
	manifest, err := readManifest(archive.File)
	if err != nil {
		return false, nil
	}
	var identity struct {
		ID string `json:"id"`
	}
	return json.Unmarshal(manifest, &identity) == nil && identity.ID == modID, nil
}

func replaceFile(root *os.Root, name string, data []byte) error {
	stageName := ".nexora-install-" + rand.Text() + ".tmp"
	staged, err := root.OpenFile(stageName, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(stageName)
	_, writeErr := staged.Write(data)
	syncErr := staged.Sync()
	closeErr := staged.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	return root.Rename(stageName, name)
}
