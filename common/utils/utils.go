package utils

import (
	"os"

	"github.com/gocarina/gocsv"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

type CSVImporter interface {
	ConvertCSVToTask(pathToCSVFile string) []model.Task
}

// Takes the file name (without extension) of a file in task-specifications and makes a task for each row in the csv file
// Returns the created array of tasks
func ReadTasks(path_to_file string) ([]*model.Task, error) {
	if path_to_file[len(path_to_file)-4:] != ".csv" {
		path_to_file += ".csv"
	}
	tasksFile, err := os.OpenFile(path_to_file, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer tasksFile.Close()

	tasks := []*model.Task{}

	if err := gocsv.UnmarshalFile(tasksFile, &tasks); err != nil { // Load tasks from file
		return nil, err
	}
	return tasks, nil
}
