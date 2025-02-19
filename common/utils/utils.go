package utils

import "gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"

type CSVImporter interface {
	ConvertCSVToTask(pathToCSVFile string) []model.Task
}
