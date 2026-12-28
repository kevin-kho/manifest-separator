package export

import (
	"fmt"
	"manifest-seperator/models"
	"os"
	"slices"
	"strings"
)

func RemoveAllKindDir() error {

	fmt.Println("Clearing /out directory")
	err := os.RemoveAll("out/")
	if err != nil {
		return err
	}

	return nil
}

func CreateKindDir(kinds map[string]bool) error {
	for kind := range kinds {
		path := fmt.Sprintf("out/%v", kind)
		fmt.Printf("Creating directory: %v\n", path)
		err := os.MkdirAll(path, 0755)
		if err != nil {
			return err
		}
	}
	return nil
}

func WriteManifestToFile(md models.ManifestDetailed) error {

	m := md.Manifest
	mb := md.ManifestByte

	filePath := fmt.Sprintf("out/%v/%v", m.Kind, m.GetFileName())

	fmt.Printf("Writing file: %v\n", filePath)
	err := os.WriteFile(filePath, mb, 0644)
	if err != nil {
		return err
	}
	return nil

}

func WriteManifestAggregatedToFile(kind string, md []models.ManifestDetailed) error {

	var curr []byte
	for _, m := range md {
		curr = append(curr, m.ManifestByte...)
		curr = append(curr, []byte("---\n")...)
	}

	filePath := fmt.Sprintf("out/%v/%v", kind, kind+".yaml")
	fmt.Printf("Writing file: %v\n", filePath)

	err := os.WriteFile(filePath, curr, 0644)
	if err != nil {
		return err
	}
	return nil

}

func WriteCmdFile(cmds []string, cmdType models.Cmd) error {
	concat := strings.Join(cmds, "\n")
	filePaths := map[models.Cmd]string{
		models.CmdDiff:  "out/diff-cmds.txt",
		models.CmdGet:   "out/get-cmds.txt",
		models.CmdApply: "out/apply-cmds.txt",
	}
	filePath, valid := filePaths[cmdType]
	if !valid {
		return fmt.Errorf("Unknown cmdType: %v", cmdType)
	}

	fmt.Printf("Writing file: %v\n", filePath)
	err := os.WriteFile(filePath, []byte(concat), 0644)
	if err != nil {
		return err
	}

	return nil
}

func HandleWrite(kinds map[string]bool, md []models.ManifestDetailed, config models.Config) error {
	err := CreateKindDir(kinds)
	if err != nil {
		return err
	}

	mp := make(map[string][]models.ManifestDetailed) // key: Kind
	for _, m := range md {
		mp[m.Kind] = append(mp[m.Kind], m)
	}

	switch config.Aggregate {
	case true:
		for kind, arr := range mp {
			err = WriteManifestAggregatedToFile(kind, arr)
		}
	case false:
		// Write Manifests
		for _, m := range md {
			err = WriteManifestToFile(m)
		}
	}
	if err != nil {
		return err
	}

	// Write kubectl command files
	if !config.GenerateCmdFiles {
		return nil
	}

	cmds, err := models.GetCommands(md, config.Aggregate)
	if err != nil {
		return err
	}

	slices.Sort(cmds.Diff)
	err = WriteCmdFile(cmds.Diff, models.CmdDiff)
	if err != nil {
		return err
	}

	slices.Sort(cmds.Get)
	err = WriteCmdFile(cmds.Get, models.CmdGet)
	if err != nil {
		return err
	}

	slices.Sort(cmds.Apply)
	err = WriteCmdFile(cmds.Apply, models.CmdApply)
	if err != nil {
		return err
	}

	return nil
}
