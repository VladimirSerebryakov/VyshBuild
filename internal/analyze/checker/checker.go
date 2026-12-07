package checker

import (
	"archive/zip"
	"bytes"
	"path"

	"homework3/internal/analyze/model"
)

type Checker struct{}

func (Checker) Check(data []byte) (string, model.Checks) {
	skippedStatus := model.CheckResult{Status: model.Skipped, Message: "ZIP не открывался."}
	checks := model.Checks{ZIPValid: skippedStatus, NonemptyFile: skippedStatus, NonemptyGoFile: skippedStatus}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		checks.ZIPValid = model.CheckResult{Status: model.Failed, Message: "Файл не удалось открыть как ZIP."}
		return model.Failed, checks
	}

	checks.ZIPValid = model.CheckResult{Status: model.Passed, Message: "Файл открывается как ZIP."}
	checks.NonemptyFile = model.CheckResult{Status: model.Failed, Message: "В архиве нет непустых обычных файлов."}
	checks.NonemptyGoFile = model.CheckResult{Status: model.Failed, Message: "В архиве нет непустого обычного файла с расширением .go."}
	for _, file := range archive.File {
		if !file.Mode().IsRegular() || file.UncompressedSize64 == 0 {
			continue
		}
		checks.NonemptyFile = model.CheckResult{Status: model.Passed, Message: "В архиве есть непустой файл."}
		if path.Ext(file.Name) == ".go" {
			checks.NonemptyGoFile = model.CheckResult{Status: model.Passed, Message: "В архиве есть непустой файл с расширением .go."}
			return model.Passed, checks
		}
	}
	return model.Failed, checks
}
