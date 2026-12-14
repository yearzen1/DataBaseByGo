package basicdb

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type KeyValue struct {
	Key   int64
	Value string
}

func (kv KeyValue) Set(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(fmt.Sprintln(strconv.FormatInt(kv.Key, 10) + ":" + kv.Value))
	if err != nil {
		return err
	}
	return nil
}

func (kv KeyValue) Get(path string, key int) (string, bool, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o644)
	if err != nil {
		return "", false, err
	}
	defer file.Close()
	var resultString string
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		line := scan.Text()
		stringArray := strings.Split(line, ":")
		result, err := strconv.Atoi(strings.TrimSpace(stringArray[0]))
		if err != nil {
			return "", false, err
		}
		if result == key {
			resultString = strings.TrimSpace(stringArray[1])
		}
	}
	if err := scan.Err(); err != nil {
		return "", false, err
	}
	if resultString == "" {
		return "", false, nil
	}
	return resultString, true, nil
}
