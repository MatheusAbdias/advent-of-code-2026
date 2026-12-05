package pkg

import (
	"bufio"
	"io"
	"os"
	"strconv"
)

func checkClose(c io.Closer, err *error) {
	if cerr := c.Close(); cerr != nil && *err == nil {
		*err = cerr
	}
}

func Readfile(filePath string) ([]int, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return []int{}, err
	}

	defer checkClose(file, &err)
	input := make([]int, 0)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		v, err := strconv.Atoi(scanner.Text())
		if err != nil {
			return []int{}, err
		}
		if err := scanner.Err(); err != nil {
			return []int{}, err
		}

		input = append(input, v)
	}

	return input, err
}
