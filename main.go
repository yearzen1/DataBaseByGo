package main

import (
	"fmt"

	basicdb "github.com/yearzen1/DataBaseByGo/basicdb"
)

const path string = "db.txt"

func main() {
	kv := basicdb.KeyValue{1, "nothing"}
	if err := kv.Set(path); err != nil {
		fmt.Println(err)
	}
	kv = basicdb.KeyValue{1, "something"}
	if err := kv.Set(path); err != nil {
		fmt.Println(err)
	}
	if str, isfind, err := kv.Get(path, 1); err != nil {
		fmt.Println(err)
	} else if isfind == true {
		fmt.Println(str)
	}
}
