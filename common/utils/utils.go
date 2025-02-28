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
func ReadTasks(file_name string) []*model.Task {
	tasksFile, err := os.OpenFile("task-specifications/"+file_name+".csv", os.O_RDONLY, os.ModePerm)
	if err != nil {
		panic(err)
	}
	defer tasksFile.Close()

	tasks := []*model.Task{}

	if err := gocsv.UnmarshalFile(tasksFile, &tasks); err != nil { // Load tasks from file
		panic(err)
	}
	return tasks
}
