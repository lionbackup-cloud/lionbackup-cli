package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/cobra/doc"

	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/cmd"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/print"
	"git.lionbackup.cloud/lionbackup/lionbackup-cli/internal/pkg/types"
)

const (
	DocsFolder = "docs"
	modulePath = "module git.lionbackup.cloud/lionbackup/lionbackup-cli"
)

// main writes the command reference to docs/ of the CLI module. Unlike the
// STACKIT CLI it does not use the Git root: the CLI lives in cli/ of a
// monorepo whose own docs/ must stay untouched.
func main() {
	moduleRoot, err := getModuleRoot()
	if err != nil {
		log.Fatalf("Error determining the module root: %v", err)
	}

	docsDir := filepath.Join(moduleRoot, DocsFolder)

	err = os.RemoveAll(docsDir)
	if err != nil {
		log.Fatalf("Error removing old documentation directory: %v", err)
	}

	err = os.Mkdir(docsDir, 0o750)
	if err != nil {
		log.Fatalf("Error creating new documentation directory: %v", err)
	}

	filePrepender := func(_ string) string {
		return ""
	}
	linkHandler := func(filename string) string {
		return fmt.Sprintf("./%s", filename)
	}
	printer := print.NewPrinter(
		os.Stdin,
		os.Stdout,
		os.Stderr,
	)
	params := &types.CmdParams{
		Printer: printer,
		Args:    os.Args,
	}

	err = doc.GenMarkdownTreeCustom(cmd.NewRootCmd(params), docsDir, filePrepender, linkHandler)
	if err != nil {
		log.Fatalf("Error generating documentation: %v", err)
	}
}

// getModuleRoot returns the working directory if it holds the CLI's go.mod.
func getModuleRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	goMod, err := os.ReadFile(filepath.Join(wd, "go.mod"))
	if err != nil || !bytes.HasPrefix(goMod, []byte(modulePath+"\n")) {
		return "", fmt.Errorf("run this from the CLI module directory (cli/), not %s", wd)
	}

	return wd, nil
}
