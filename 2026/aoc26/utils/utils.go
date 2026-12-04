package utils

import (
	"bufio"
	"os"
	"strings"
)

func ReadInputFile(filename string) []string {
	var data []string

	fptr, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer fptr.Close()

	file := bufio.NewScanner(fptr)
	for file.Scan() {
		line := file.Text()
		if line != "" && !strings.HasPrefix(line, "//") {
			data = append(data, file.Text())
		}
	}

	return data
}
