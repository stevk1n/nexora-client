package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testJar(t *testing.T, id, version, game string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	file, err := archive.Create("fabric.mod.json")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fmt.Fprintf(file, `{"id":%q,"version":%q,"environment":"client","depends":{"minecraft":%q,"fabricloader":">=0.20.1"}}`,
		id, version, "="+game)
	if err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func installVersion(t *testing.T, root, version string) (string, error) {
	t.Helper()
	data := testJar(t, modID, version, minecraftVersion)
	release, err := validateRelease(data)
	if err != nil {
		t.Fatal(err)
	}
	return install(root, data, release)
}

func assertInstalled(t *testing.T, root, version string) {
	t.Helper()
	mods, err := os.OpenRoot(filepath.Join(root, "mods"))
	if err != nil {
		t.Fatal(err)
	}
	defer mods.Close()
	actual, _, err := installedRelease(mods)
	if err != nil || actual != version {
		t.Fatalf("installedRelease = %q, %v; want %q", actual, err, version)
	}
}

func TestInstallAndUpdate(t *testing.T) {
	root := t.TempDir()
	otherProfile := t.TempDir()
	world := filepath.Join(root, "world-marker")
	if err := os.WriteFile(world, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct{ version, message string }{
		{"0.0.1", "Installed Nexora 0.0.1"},
		{"0.0.1", "already installed"},
		{"0.0.10", "Updated Nexora 0.0.1 to 0.0.10"},
	} {
		message, err := installVersion(t, root, step.version)
		if err != nil || !strings.Contains(message, step.message) {
			t.Fatalf("install = %q, %v; want %q", message, err, step.message)
		}
		assertInstalled(t, root, step.version)
	}

	if _, err := installVersion(t, root, "0.0.2"); err == nil {
		t.Fatal("older installer overwrote a newer version")
	}
	assertInstalled(t, root, "0.0.10")
	contents, err := os.ReadFile(world)
	if err != nil || string(contents) != "keep" {
		t.Fatalf("profile file changed: %q, %v", contents, err)
	}
	if _, err := os.Stat(filepath.Join(otherProfile, "mods")); !os.IsNotExist(err) {
		t.Fatal("unselected profile changed")
	}
	entries, err := os.ReadDir(filepath.Join(root, "mods"))
	if err != nil || len(entries) != 2 || entries[0].Name() != receiptName || entries[1].Name() != managedName {
		t.Fatalf("unexpected mods directory contents: %v, %v", entries, err)
	}
}

func TestPreservesUnmanagedJars(t *testing.T) {
	for _, tc := range []struct {
		name, id, expected string
	}{
		{"another-mod.jar", "other", ""},
		{".disabled-nexora.jar", modID, ""},
		{"disabled-nexora.JAR", modID, ""},
		{"arbitrary-name.jar", modID, "another Nexora JAR"},
		{managedName, "other", "cannot replace"},
		{managedName, modID, "was not installed by this installer"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			mods := filepath.Join(root, "mods")
			if err := os.Mkdir(mods, 0700); err != nil {
				t.Fatal(err)
			}
			original := testJar(t, tc.id, "0.0.1", minecraftVersion)
			path := filepath.Join(mods, tc.name)
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}

			_, err := installVersion(t, root, "0.0.2")
			if (tc.expected == "" && err != nil) ||
				(tc.expected != "" && (err == nil || !strings.Contains(err.Error(), tc.expected))) {
				t.Fatalf("install returned %v, want %q", err, tc.expected)
			}
			data, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(original, data) {
				t.Fatal("existing JAR was changed")
			}
		})
	}
}

func TestRejectsWrongPayload(t *testing.T) {
	for _, data := range [][]byte{
		[]byte("not a ZIP"),
		testJar(t, "other", "0.0.1", minecraftVersion),
		testJar(t, modID, "0.0.1", "26.1.3"),
		testJar(t, modID, "0.0.01", minecraftVersion),
	} {
		if _, err := validateRelease(data); err == nil {
			t.Fatal("invalid package accepted")
		}
	}
}

func TestRefusesConcurrentInstall(t *testing.T) {
	root := t.TempDir()
	_, err := installVersion(t, root, "0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "mods", ".nexora-install.lock"), 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := installVersion(t, root, "0.0.2"); err == nil {
		t.Fatal("installer ignored an existing lock")
	}
	assertInstalled(t, root, "0.0.1")
}

func TestRejectsSymlinkTarget(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "keep.jar")
	original := testJar(t, modID, "0.0.1", minecraftVersion)
	if err := os.WriteFile(outside, original, 0600); err != nil {
		t.Fatal(err)
	}
	mods := filepath.Join(root, "mods")
	if err := os.Mkdir(mods, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(mods, managedName)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if _, err := installVersion(t, root, "0.0.2"); err == nil {
		t.Fatal("symlink target accepted")
	}
	data, err := os.ReadFile(outside)
	if err != nil || !bytes.Equal(original, data) {
		t.Fatal("external JAR was changed")
	}
}

func TestRetriesAfterReceiptWrittenBeforeReplacement(t *testing.T) {
	root := t.TempDir()
	if _, err := installVersion(t, root, "0.0.1"); err != nil {
		t.Fatal(err)
	}
	oldJar := testJar(t, modID, "0.0.1", minecraftVersion)
	newJar := testJar(t, modID, "0.0.2", minecraftVersion)
	receipt := digest(newJar) + "\n" + digest(oldJar) + "\n"
	path := filepath.Join(root, "mods", receiptName)
	if err := os.WriteFile(path, []byte(receipt), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := installVersion(t, root, "0.0.2"); err != nil {
		t.Fatal(err)
	}
	assertInstalled(t, root, "0.0.2")
}
