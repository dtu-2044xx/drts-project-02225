package utils

import (
	"os"

	"github.com/gocarina/gocsv"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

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

// Takes a list filepath and list of ResponseTimeRes and creates a CSV file containing the tasks' names and their WCRT
func WriteResponseTimeRes(filePath string, result []model.ResponseTimeRes) error {
	resultFile, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, os.ModePerm)
	if err != nil {
		return err
	}
	defer resultFile.Close()

	err = gocsv.MarshalFile(result, resultFile)
	if err != nil {
		return err
	}

	return nil
}

func ReadResponseTimeRes(path_to_file string) ([]*model.ResponseTimeRes, error) {
	if path_to_file[len(path_to_file)-4:] != ".csv" {
		path_to_file += ".csv"
	}
	dataFile, err := os.OpenFile(path_to_file, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, err
	}
	defer dataFile.Close()

	responeTime := []*model.ResponseTimeRes{}

	if err := gocsv.UnmarshalFile(dataFile, &responeTime); err != nil { // Load tasks from file
		return nil, err
	}
	return responeTime, nil
}
