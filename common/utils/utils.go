package utils

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gocarina/gocsv"
	"gitlab.gbar.dtu.dk/02225-group-27/drts-project/common/model"
)

// Takes the file name (without extension) of a file in task-specifications and makes a task for each row in the csv file
// Returns the created array of tasks
func ReadModels(pathToTasks, pathToArch, pathToBudget string) ([]*model.Task, []*model.Architecture, []*model.Budget, error) {
	// Open task file
	if pathToTasks[len(pathToTasks)-4:] != ".csv" {
		pathToTasks += ".csv"
	}
	tasksFile, err := os.OpenFile(pathToTasks, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, nil, nil, err
	}
	defer tasksFile.Close()

	// Open arch file
	if pathToArch[len(pathToArch)-4:] != ".csv" {
		pathToArch += ".csv"
	}
	archFile, err := os.OpenFile(pathToArch, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, nil, nil, err
	}
	defer archFile.Close()

	// Open budget file
	if pathToBudget[len(pathToBudget)-4:] != ".csv" {
		pathToBudget += ".csv"
	}
	budgetFile, err := os.OpenFile(pathToBudget, os.O_RDONLY, os.ModePerm)
	if err != nil {
		return nil, nil, nil, err
	}
	defer budgetFile.Close()

	tasks := []*model.Task{}
	archs := []*model.Architecture{}
	budgets := []*model.Budget{}

	if err := gocsv.UnmarshalFile(tasksFile, &tasks); err != nil { // Load tasks from file
		return nil, nil, nil, err
	}

	if err := gocsv.UnmarshalFile(archFile, &archs); err != nil { // Load archs from file
		return nil, nil, nil, err
	}

	if err := gocsv.UnmarshalFile(budgetFile, &budgets); err != nil { // Load budgets from file
		return nil, nil, nil, err
	}

	return tasks, archs, budgets, nil
}

// Returns path to tasks, architecture and budgets
func GetTaskSpecificationFiles(nonArgPath string) (string, string, string) {
	args := os.Args[1:]
	requiredFiles := []string{"tasks.csv", "architecture.csv", "budgets.csv"}
	missingFiles := []string{}
	fullPaths := []string{}

	if len(args) == 1 || nonArgPath != "" {
		var dir string
		if nonArgPath != "" {
			dir = nonArgPath
		} else {
			dir = args[0]
		}
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			fmt.Println("Invalid directory: ", dir)
			os.Exit(1)
		}

		for _, file := range requiredFiles {
			fullPath := filepath.Join(dir, file)
			fullPaths = append(fullPaths, fullPath)
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				missingFiles = append(missingFiles, file)
			}
		}

		if len(missingFiles) != 0 {
			fmt.Println("Missing files:", missingFiles)
			os.Exit(1)
		}

	} else if len(args) == 3 {
		fullPaths = args
	} else {
		fmt.Println("Valid program arguments:")
		fmt.Println("  program <task-specification-directory>")
		fmt.Println("  program <tasks> <architecture> <budget>")
		os.Exit(1)
	}

	return fullPaths[0], fullPaths[1], fullPaths[2]
}

func WriteToJSONFile(filePath string, obj any) error {
	folderPath := filepath.Dir(filePath)
	err := os.MkdirAll(folderPath, os.ModePerm)
	if err != nil {
		return err
	}
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	err = encoder.Encode(obj)
	if err != nil {
		return err
	}
	return nil
}

// The following 3 functions were made by copilot.microsoft.com, using the prompt "In GoLang give me a function to calculate the Least Common Multiplier of a list of integers"
// Function to calculate the Greatest Common Divisor (GCD) of two integers
func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// Function to calculate the Least Common Multiple (LCM) of two integers
func lcm(a, b int) int {
	return a / gcd(a, b) * b
}

// Function to calculate the LCM of a list of integers
func LcmOfList(numbers []int) int {
	if len(numbers) == 0 {
		return 0
	}

	result := numbers[0]
	for i := 1; i < len(numbers); i++ {
		result = lcm(result, numbers[i])
	}

	return result
}
